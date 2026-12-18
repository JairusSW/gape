package main

import (
	"errors"
	"fmt"
)

type eventType string

const (
	evOpened    eventType = "AccountOpened"
	evDeposited eventType = "MoneyDeposited"
	evWithdrawn eventType = "MoneyWithdrawn"
)

type domainEvent struct {
	streamID string
	version  int
	kind     eventType
	amount   int64
}

type accountSnapshot struct {
	version int
	opened  bool
	balance int64
}

type eventStore struct {
	streams   map[string][]domainEvent
	snapshots map[string]accountSnapshot
	allEvents []domainEvent
}

func newEventStore() *eventStore {
	return &eventStore{
		streams:   make(map[string][]domainEvent),
		snapshots: make(map[string]accountSnapshot),
	}
}

func (es *eventStore) Append(streamID string, expectedVersion int, evs ...domainEvent) error {
	cur := es.streams[streamID]
	if len(cur) != expectedVersion {
		return errors.New("optimistic concurrency conflict")
	}
	for i := range evs {
		evs[i].streamID = streamID
		evs[i].version = expectedVersion + i + 1
		cur = append(cur, evs[i])
		es.allEvents = append(es.allEvents, evs[i])
	}
	es.streams[streamID] = cur
	return nil
}

func (es *eventStore) SaveSnapshot(streamID string, snap accountSnapshot) {
	es.snapshots[streamID] = snap
}

// Command-side aggregate reconstructed from snapshot + tail events.
type accountAggregate struct {
	id      string
	version int
	opened  bool
	balance int64
	replays int
}

func loadAccount(es *eventStore, id string) *accountAggregate {
	agg := &accountAggregate{id: id}
	startIdx := 0
	if snap, ok := es.snapshots[id]; ok {
		agg.version = snap.version
		agg.opened = snap.opened
		agg.balance = snap.balance
		startIdx = snap.version
	}
	stream := es.streams[id]
	for i := startIdx; i < len(stream); i++ {
		agg.apply(stream[i])
		agg.replays++
	}
	return agg
}

func (a *accountAggregate) apply(ev domainEvent) {
	a.version = ev.version
	switch ev.kind {
	case evOpened:
		a.opened = true
		a.balance = ev.amount
	case evDeposited:
		a.balance += ev.amount
	case evWithdrawn:
		a.balance -= ev.amount
	}
}

func (a *accountAggregate) Open(es *eventStore, initial int64) error {
	if a.opened || initial < 0 {
		return errors.New("invalid open")
	}
	return es.Append(a.id, a.version, domainEvent{kind: evOpened, amount: initial})
}

func (a *accountAggregate) Deposit(es *eventStore, amt int64) error {
	if !a.opened || amt <= 0 {
		return errors.New("invalid deposit")
	}
	return es.Append(a.id, a.version, domainEvent{kind: evDeposited, amount: amt})
}

func (a *accountAggregate) Withdraw(es *eventStore, amt int64) error {
	if !a.opened || amt <= 0 || a.balance < amt {
		return errors.New("insufficient funds")
	}
	return es.Append(a.id, a.version, domainEvent{kind: evWithdrawn, amount: amt})
}

// Query-side CQRS read model projection.
type ledgerProjection struct {
	balances     map[string]int64
	totalDeposit int64
	totalWithdr  int64
	txCount      int
}

func buildProjection(es *eventStore) *ledgerProjection {
	p := &ledgerProjection{balances: make(map[string]int64)}
	for _, ev := range es.allEvents {
		switch ev.kind {
		case evOpened:
			p.balances[ev.streamID] = ev.amount
		case evDeposited:
			p.balances[ev.streamID] += ev.amount
			p.totalDeposit += ev.amount
			p.txCount++
		case evWithdrawn:
			p.balances[ev.streamID] -= ev.amount
			p.totalWithdr += ev.amount
			p.txCount++
		}
	}
	return p
}

func main() {
	es := newEventStore()

	// Open two accounts and perform transactions.
	a1 := loadAccount(es, "acct-1")
	if err := a1.Open(es, 1000); err != nil {
		panic(err)
	}
	for i := 0; i < 10; i++ {
		a := loadAccount(es, "acct-1")
		if err := a.Deposit(es, 100); err != nil {
			panic(err)
		}
	}
	// Take snapshot at version 11 (balance 2000).
	snapAgg := loadAccount(es, "acct-1")
	if snapAgg.balance != 2000 || snapAgg.version != 11 {
		panic(fmt.Sprintf("unexpected state before snapshot: %+v", snapAgg))
	}
	es.SaveSnapshot("acct-1", accountSnapshot{version: snapAgg.version, opened: snapAgg.opened, balance: snapAgg.balance})

	// Apply 2 more events after snapshot.
	if err := loadAccount(es, "acct-1").Withdraw(es, 450); err != nil {
		panic(err)
	}
	if err := loadAccount(es, "acct-1").Deposit(es, 50); err != nil {
		panic(err)
	}

	// Reloading acct-1 should only replay 2 events thanks to snapshot.
	reloaded := loadAccount(es, "acct-1")
	if reloaded.replays != 2 || reloaded.balance != 1600 {
		panic(fmt.Sprintf("snapshot replay mismatch: replays=%d balance=%d", reloaded.replays, reloaded.balance))
	}

	// Overdraft must be rejected.
	if err := reloaded.Withdraw(es, 5000); err == nil {
		panic("expected overdraft rejection")
	}

	// Optimistic concurrency conflict check.
	stale1 := loadAccount(es, "acct-1")
	stale2 := loadAccount(es, "acct-1")
	if err := stale1.Deposit(es, 10); err != nil {
		panic(err)
	}
	if err := stale2.Deposit(es, 20); err == nil {
		panic("expected optimistic concurrency conflict")
	}

	// Verify CQRS projection matches aggregate state.
	if err := loadAccount(es, "acct-2").Open(es, 300); err != nil {
		panic(err)
	}
	proj := buildProjection(es)
	if proj.balances["acct-1"] != 1610 || proj.balances["acct-2"] != 300 {
		panic(fmt.Sprintf("projection balances mismatch: %v", proj.balances))
	}
	if proj.totalDeposit != 1060 || proj.totalWithdr != 450 {
		panic(fmt.Sprintf("projection totals mismatch: dep=%d wd=%d", proj.totalDeposit, proj.totalWithdr))
	}

	fmt.Println("OK: projects/p044_event_sourcing")
}
