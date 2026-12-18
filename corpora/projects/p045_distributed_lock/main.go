package main

import (
	"errors"
	"fmt"
)

var (
	errLockHeld   = errors.New("lock held by another owner")
	errDeadlock   = errors.New("deadlock detected")
	errStaleFence = errors.New("stale fencing token")
)

type lease struct {
	owner     string
	token     uint64
	expiresAt int64
}

type lockManager struct {
	clock     int64
	nextToken uint64
	locks     map[string]lease
	waitingOn map[string]string // waiter -> resource
}

func newLockManager() *lockManager {
	return &lockManager{
		locks:     make(map[string]lease),
		waitingOn: make(map[string]string),
	}
}

func (lm *lockManager) Advance(delta int64) {
	lm.clock += delta
	for res, l := range lm.locks {
		if lm.clock >= l.expiresAt {
			delete(lm.locks, res)
		}
	}
}

func (lm *lockManager) hasWaitCycle(waiter, targetResource string) bool {
	// Follow waiter -> resource -> current owner -> waited resource -> ...
	curRes := targetResource
	visited := map[string]bool{waiter: true}
	for {
		l, ok := lm.locks[curRes]
		if !ok || lm.clock >= l.expiresAt {
			return false
		}
		if visited[l.owner] {
			return true
		}
		visited[l.owner] = true
		nextRes, waiting := lm.waitingOn[l.owner]
		if !waiting {
			return false
		}
		curRes = nextRes
	}
}

func (lm *lockManager) Acquire(owner, resource string, ttl int64) (uint64, error) {
	if l, ok := lm.locks[resource]; ok && lm.clock < l.expiresAt {
		if l.owner == owner {
			// Renew existing lease.
			l.expiresAt = lm.clock + ttl
			lm.locks[resource] = l
			return l.token, nil
		}
		if lm.hasWaitCycle(owner, resource) {
			return 0, errDeadlock
		}
		lm.waitingOn[owner] = resource
		return 0, errLockHeld
	}
	delete(lm.waitingOn, owner)
	lm.nextToken++
	lm.locks[resource] = lease{
		owner:     owner,
		token:     lm.nextToken,
		expiresAt: lm.clock + ttl,
	}
	return lm.nextToken, nil
}

func (lm *lockManager) Release(owner, resource string, token uint64) bool {
	l, ok := lm.locks[resource]
	if !ok || l.owner != owner || l.token != token {
		return false
	}
	delete(lm.locks, resource)
	return true
}

// Protected storage node enforcing monotonically increasing fencing tokens.
type fencedResource struct {
	highestToken uint64
	value        string
}

func (fr *fencedResource) Write(token uint64, val string) error {
	if token < fr.highestToken {
		return errStaleFence
	}
	fr.highestToken = token
	fr.value = val
	return nil
}

func main() {
	lm := newLockManager()
	store := &fencedResource{}

	// Client A acquires lock on res1 with TTL 10.
	tokA, err := lm.Acquire("A", "res1", 10)
	if err != nil || tokA != 1 {
		panic(fmt.Sprintf("A acquire failed: tok=%d err=%v", tokA, err))
	}

	// Client B tries to acquire res1 -> blocked.
	if _, err := lm.Acquire("B", "res1", 10); err != errLockHeld {
		panic(fmt.Sprintf("expected errLockHeld, got %v", err))
	}

	// Advance logical clock past A's lease expiry; B now acquires with higher token.
	lm.Advance(12)
	tokB, err := lm.Acquire("B", "res1", 10)
	if err != nil || tokB <= tokA {
		panic(fmt.Sprintf("B acquire after expiry failed: tok=%d err=%v", tokB, err))
	}

	// B writes with tokB, then paused A attempts a stale write with tokA -> rejected!
	if err := store.Write(tokB, "from-B"); err != nil {
		panic(err)
	}
	if err := store.Write(tokA, "stale-from-A"); err != errStaleFence {
		panic(fmt.Sprintf("expected stale fencing rejection, got %v", err))
	}
	if store.value != "from-B" {
		panic("stale write corrupted storage")
	}
	if !lm.Release("B", "res1", tokB) {
		panic("B release failed")
	}

	// Deadlock detection: C holds rX, D holds rY; C waits on rY, then D waits on rX -> cycle!
	if _, err := lm.Acquire("C", "rX", 20); err != nil {
		panic(err)
	}
	if _, err := lm.Acquire("D", "rY", 20); err != nil {
		panic(err)
	}
	if _, err := lm.Acquire("C", "rY", 20); err != errLockHeld {
		panic(fmt.Sprintf("C waiting on rY expected errLockHeld, got %v", err))
	}
	if _, err := lm.Acquire("D", "rX", 20); err != errDeadlock {
		panic(fmt.Sprintf("D waiting on rX expected errDeadlock, got %v", err))
	}

	fmt.Println("OK: projects/p045_distributed_lock")
}
