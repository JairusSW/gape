package main

import (
	"fmt"
	"strings"
	"sync"
)

type pubMsg struct {
	topic   string
	payload string
}

type subscriber struct {
	id      int
	pattern []string
	ch      chan pubMsg
}

type broker struct {
	mu     sync.RWMutex
	nextID int
	subs   map[int]*subscriber
}

func newBroker() *broker {
	return &broker{subs: make(map[int]*subscriber)}
}

func matchTokens(pat, topic []string) bool {
	return matchDP(pat, topic, 0, 0)
}

func matchDP(pat, topic []string, pi, ti int) bool {
	for pi < len(pat) && ti < len(topic) {
		switch pat[pi] {
		case "#":
			// '#' matches zero or more segments.
			if pi == len(pat)-1 {
				return true
			}
			for skip := ti; skip <= len(topic); skip++ {
				if matchDP(pat, topic, pi+1, skip) {
					return true
				}
			}
			return false
		case "*":
			pi++
			ti++
		default:
			if pat[pi] != topic[ti] {
				return false
			}
			pi++
			ti++
		}
	}
	for pi < len(pat) && pat[pi] == "#" {
		pi++
	}
	return pi == len(pat) && ti == len(topic)
}

func (b *broker) Subscribe(pattern string, buf int) (int, <-chan pubMsg) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.nextID++
	sub := &subscriber{
		id:      b.nextID,
		pattern: strings.Split(pattern, "."),
		ch:      make(chan pubMsg, buf),
	}
	b.subs[sub.id] = sub
	return sub.id, sub.ch
}

func (b *broker) Unsubscribe(id int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if sub, ok := b.subs[id]; ok {
		close(sub.ch)
		delete(b.subs, id)
	}
}

func (b *broker) Publish(topic, payload string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	segs := strings.Split(topic, ".")
	delivered := 0
	for _, sub := range b.subs {
		if matchTokens(sub.pattern, segs) {
			sub.ch <- pubMsg{topic: topic, payload: payload}
			delivered++
		}
	}
	return delivered
}

func drain(ch <-chan pubMsg) []string {
	var out []string
	for {
		select {
		case m, ok := <-ch:
			if !ok {
				return out
			}
			out = append(out, m.topic+":"+m.payload)
		default:
			return out
		}
	}
}

func main() {
	b := newBroker()

	idExact, chExact := b.Subscribe("orders.us.created", 16)
	idStar, chStar := b.Subscribe("orders.*.created", 16)
	idHash, chHash := b.Subscribe("orders.#", 16)
	idMidHash, chMidHash := b.Subscribe("metrics.#.cpu", 16)

	if n := b.Publish("orders.us.created", "1"); n != 3 {
		panic(fmt.Sprintf("expected 3 deliveries, got %d", n))
	}
	if n := b.Publish("orders.eu.created", "2"); n != 2 {
		panic(fmt.Sprintf("expected 2 deliveries, got %d", n))
	}
	if n := b.Publish("orders.eu.shipped", "3"); n != 1 {
		panic(fmt.Sprintf("expected 1 delivery, got %d", n))
	}
	if n := b.Publish("orders", "0"); n != 1 { // orders.# matches 0 trailing segments
		panic(fmt.Sprintf("expected 1 delivery for orders, got %d", n))
	}
	if n := b.Publish("metrics.prod.web01.cpu", "85"); n != 1 {
		panic(fmt.Sprintf("expected 1 delivery for metrics.prod.web01.cpu, got %d", n))
	}
	if n := b.Publish("metrics.cpu", "40"); n != 1 {
		panic(fmt.Sprintf("expected 1 delivery for metrics.cpu, got %d", n))
	}
	if n := b.Publish("metrics.prod.mem", "60"); n != 0 {
		panic(fmt.Sprintf("expected 0 deliveries for metrics.prod.mem, got %d", n))
	}

	if got := drain(chExact); len(got) != 1 || got[0] != "orders.us.created:1" {
		panic(fmt.Sprintf("exact sub mismatch: %v", got))
	}
	if got := drain(chStar); len(got) != 2 {
		panic(fmt.Sprintf("star sub mismatch: %v", got))
	}
	if got := drain(chHash); len(got) != 4 {
		panic(fmt.Sprintf("hash sub mismatch: %v", got))
	}
	if got := drain(chMidHash); len(got) != 2 {
		panic(fmt.Sprintf("midHash sub mismatch: %v", got))
	}

	b.Unsubscribe(idExact)
	b.Unsubscribe(idStar)
	b.Unsubscribe(idHash)
	b.Unsubscribe(idMidHash)
	if n := b.Publish("orders.us.created", "after"); n != 0 {
		panic("expected 0 deliveries after unsubscribe")
	}

	fmt.Println("OK: projects/p041_pubsub_broker")
}
