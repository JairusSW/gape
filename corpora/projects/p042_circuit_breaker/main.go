package main

import (
	"errors"
	"fmt"
)

type cbState int

const (
	cbClosed cbState = iota
	cbOpen
	cbHalfOpen
)

var errCircuitOpen = errors.New("circuit breaker open")

type circuitBreaker struct {
	state            cbState
	failCount        int
	successCount     int
	failThreshold    int
	successThreshold int
	openTimeout      int64
	openedAt         int64
	clock            *int64
}

func newCircuitBreaker(failThresh, succThresh int, openTimeout int64, clock *int64) *circuitBreaker {
	return &circuitBreaker{
		state:            cbClosed,
		failThreshold:    failThresh,
		successThreshold: succThresh,
		openTimeout:      openTimeout,
		clock:            clock,
	}
}

func (cb *circuitBreaker) Execute(fn func() error) error {
	now := *cb.clock
	if cb.state == cbOpen {
		if now-cb.openedAt >= cb.openTimeout {
			cb.state = cbHalfOpen
			cb.successCount = 0
		} else {
			return errCircuitOpen
		}
	}
	err := fn()
	if err != nil {
		cb.failCount++
		if cb.state == cbHalfOpen || cb.failCount >= cb.failThreshold {
			cb.state = cbOpen
			cb.openedAt = now
			cb.successCount = 0
		}
		return err
	}
	if cb.state == cbHalfOpen {
		cb.successCount++
		if cb.successCount >= cb.successThreshold {
			cb.state = cbClosed
			cb.failCount = 0
			cb.successCount = 0
		}
	} else {
		cb.failCount = 0
	}
	return nil
}

// Token bucket rate limiter using a logical clock (milliseconds).
type tokenBucket struct {
	capacity   float64
	tokens     float64
	refillRate float64 // tokens per ms
	lastRefill int64
	clock      *int64
}

func newTokenBucket(capacity, ratePerSec float64, clock *int64) *tokenBucket {
	return &tokenBucket{
		capacity:   capacity,
		tokens:     capacity,
		refillRate: ratePerSec / 1000.0,
		lastRefill: *clock,
		clock:      clock,
	}
}

func (tb *tokenBucket) Allow(cost float64) bool {
	now := *tb.clock
	elapsed := float64(now - tb.lastRefill)
	if elapsed > 0 {
		tb.tokens += elapsed * tb.refillRate
		if tb.tokens > tb.capacity {
			tb.tokens = tb.capacity
		}
		tb.lastRefill = now
	}
	if tb.tokens >= cost {
		tb.tokens -= cost
		return true
	}
	return false
}

// Sliding-window log rate limiter.
type slidingWindowLimiter struct {
	limit      int
	windowMs   int64
	timestamps []int64
	clock      *int64
}

func newSlidingWindow(limit int, windowMs int64, clock *int64) *slidingWindowLimiter {
	return &slidingWindowLimiter{limit: limit, windowMs: windowMs, clock: clock}
}

func (sw *slidingWindowLimiter) Allow() bool {
	now := *sw.clock
	cutoff := now - sw.windowMs
	keep := 0
	for keep < len(sw.timestamps) && sw.timestamps[keep] <= cutoff {
		keep++
	}
	sw.timestamps = sw.timestamps[keep:]
	if len(sw.timestamps) >= sw.limit {
		return false
	}
	sw.timestamps = append(sw.timestamps, now)
	return true
}

func main() {
	var now int64 = 1000
	cb := newCircuitBreaker(3, 2, 500, &now)
	boom := errors.New("downstream error")

	// 3 consecutive failures open the circuit.
	for i := 0; i < 3; i++ {
		if err := cb.Execute(func() error { return boom }); err != boom {
			panic("expected downstream error")
		}
	}
	if cb.state != cbOpen {
		panic("circuit should be open")
	}
	// Calls while open fail fast without invoking fn.
	called := false
	if err := cb.Execute(func() error { called = true; return nil }); err != errCircuitOpen || called {
		panic("open circuit must fail fast")
	}

	// Advance clock past openTimeout -> half-open.
	now += 500
	if err := cb.Execute(func() error { return nil }); err != nil {
		panic("half-open probe 1 failed")
	}
	if cb.state != cbHalfOpen {
		panic("should remain half-open after 1/2 successes")
	}
	if err := cb.Execute(func() error { return nil }); err != nil {
		panic("half-open probe 2 failed")
	}
	if cb.state != cbClosed {
		panic("should close after 2/2 successes")
	}

	// Token bucket: capacity 5, refill 10/sec (1 per 100ms).
	tb := newTokenBucket(5, 10, &now)
	for i := 0; i < 5; i++ {
		if !tb.Allow(1) {
			panic("initial burst should succeed")
		}
	}
	if tb.Allow(1) {
		panic("bucket should be empty")
	}
	now += 250 // +2.5 tokens
	if !tb.Allow(2) || tb.Allow(1) {
		panic("refill math mismatch")
	}

	// Sliding window: 3 req per 1000ms.
	sw := newSlidingWindow(3, 1000, &now)
	if !sw.Allow() {
		panic("sw 1")
	}
	now += 200
	if !sw.Allow() {
		panic("sw 2")
	}
	now += 200
	if !sw.Allow() {
		panic("sw 3")
	}
	if sw.Allow() {
		panic("sw 4 should be rejected")
	}
	now += 601 // first request expired
	if !sw.Allow() {
		panic("sw should allow after oldest expired")
	}

	fmt.Println("OK: projects/p042_circuit_breaker")
}
