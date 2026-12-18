package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

var errMailboxFull = errors.New("mailbox full")

type envelope[M any, R any] struct {
	msg   M
	reply chan R
}

type actorRef[M any, R any] struct {
	name        string
	mailbox     chan envelope[M, R]
	stopCh      chan struct{}
	doneCh      chan struct{}
	restarts    atomic.Int32
	maxRestarts int
	factory     func() func(M) R
	wg          sync.WaitGroup
}

func spawnActor[M any, R any](name string, bufSize, maxRestarts int, factory func() func(M) R) *actorRef[M, R] {
	a := &actorRef[M, R]{
		name:        name,
		mailbox:     make(chan envelope[M, R], bufSize),
		stopCh:      make(chan struct{}),
		doneCh:      make(chan struct{}),
		maxRestarts: maxRestarts,
		factory:     factory,
	}
	a.wg.Add(1)
	go a.supervise()
	return a
}

func (a *actorRef[M, R]) supervise() {
	defer a.wg.Done()
	defer close(a.doneCh)
	for {
		crashed := a.runLoop()
		if !crashed {
			return
		}
		if int(a.restarts.Add(1)) > a.maxRestarts {
			return
		}
	}
}

func (a *actorRef[M, R]) runLoop() (crashed bool) {
	handler := a.factory()
	defer func() {
		if r := recover(); r != nil {
			crashed = true
		}
	}()
	for {
		select {
		case <-a.stopCh:
			return false
		case env := <-a.mailbox:
			res := handler(env.msg)
			if env.reply != nil {
				env.reply <- res
			}
		}
	}
}

func (a *actorRef[M, R]) Tell(msg M) error {
	select {
	case a.mailbox <- envelope[M, R]{msg: msg}:
		return nil
	default:
		return errMailboxFull
	}
}

func (a *actorRef[M, R]) Ask(msg M) (R, error) {
	reply := make(chan R, 1)
	select {
	case a.mailbox <- envelope[M, R]{msg: msg, reply: reply}:
	default:
		var zero R
		return zero, errMailboxFull
	}
	select {
	case res := <-reply:
		return res, nil
	case <-a.doneCh:
		var zero R
		return zero, errors.New("actor terminated")
	}
}

func (a *actorRef[M, R]) Stop() {
	close(a.stopCh)
	a.wg.Wait()
}

type counterMsg struct {
	op    string // "add", "get", "crash"
	delta int
}

func main() {
	// Counter actor that resets state on supervision restart.
	counter := spawnActor("counter", 16, 3, func() func(counterMsg) int {
		val := 0
		return func(m counterMsg) int {
			switch m.op {
			case "add":
				val += m.delta
				return val
			case "get":
				return val
			case "crash":
				panic("simulated actor failure")
			default:
				return val
			}
		}
	})

	// Tell messages asynchronously.
	for i := 1; i <= 10; i++ {
		if err := counter.Tell(counterMsg{op: "add", delta: i}); err != nil {
			panic(err)
		}
	}
	got, err := counter.Ask(counterMsg{op: "get"})
	if err != nil || got != 55 {
		panic(fmt.Sprintf("expected 55, got %d (err=%v)", got, err))
	}

	// Trigger a crash; supervisor restarts the actor with fresh state (val=0).
	if err := counter.Tell(counterMsg{op: "crash"}); err != nil {
		panic(err)
	}
	if err := counter.Tell(counterMsg{op: "add", delta: 7}); err != nil {
		panic(err)
	}
	got2, err := counter.Ask(counterMsg{op: "get"})
	if err != nil || got2 != 7 {
		panic(fmt.Sprintf("after restart expected 7, got %d (err=%v)", got2, err))
	}
	if counter.restarts.Load() != 1 {
		panic(fmt.Sprintf("expected 1 restart, got %d", counter.restarts.Load()))
	}
	counter.Stop()

	// Verify bounded mailbox backpressure.
	block := make(chan struct{})
	slow := spawnActor("slow", 2, 0, func() func(int) int {
		return func(x int) int {
			<-block
			return x
		}
	})
	// Fill active worker + 2 buffered slots; 4th send must fail with errMailboxFull.
	var fullErr error
	for i := 0; i < 6; i++ {
		if err := slow.Tell(i); err == errMailboxFull {
			fullErr = err
			break
		}
	}
	close(block)
	slow.Stop()
	if fullErr != errMailboxFull {
		panic("expected errMailboxFull on bounded mailbox")
	}

	fmt.Println("OK: projects/p039_actor_system")
}
