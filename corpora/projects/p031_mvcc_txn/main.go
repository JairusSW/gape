package main

import (
	"errors"
	"fmt"
)

var errWriteConflict = errors.New("write-write conflict")

type version struct {
	ts      uint64
	val     string
	deleted bool
}

type mvccStore struct {
	clock    uint64
	versions map[string][]version // appended in increasing commit ts
}

func newMVCCStore() *mvccStore {
	return &mvccStore{versions: make(map[string][]version)}
}

type txn struct {
	store    *mvccStore
	readTS   uint64
	writes   map[string]version
	aborted  bool
	commited bool
}

func (s *mvccStore) Begin() *txn {
	return &txn{
		store:  s,
		readTS: s.clock,
		writes: make(map[string]version),
	}
}

func (t *txn) Get(key string) (string, bool) {
	if w, ok := t.writes[key]; ok {
		if w.deleted {
			return "", false
		}
		return w.val, true
	}
	vs := t.store.versions[key]
	for i := len(vs) - 1; i >= 0; i-- {
		if vs[i].ts <= t.readTS {
			if vs[i].deleted {
				return "", false
			}
			return vs[i].val, true
		}
	}
	return "", false
}

func (t *txn) Put(key, val string) {
	t.writes[key] = version{val: val}
}

func (t *txn) Delete(key string) {
	t.writes[key] = version{deleted: true}
}

func (t *txn) Rollback() {
	t.writes = nil
	t.aborted = true
}

func (t *txn) Commit() (uint64, error) {
	if t.aborted || t.commited {
		return 0, errors.New("transaction already finalized")
	}
	// First-committer-wins conflict check: any key we wrote must not have a committed version > readTS.
	for k := range t.writes {
		vs := t.store.versions[k]
		if len(vs) > 0 && vs[len(vs)-1].ts > t.readTS {
			t.aborted = true
			return 0, errWriteConflict
		}
	}
	t.store.clock++
	commitTS := t.store.clock
	for k, w := range t.writes {
		w.ts = commitTS
		t.store.versions[k] = append(t.store.versions[k], w)
	}
	t.commited = true
	return commitTS, nil
}

func (s *mvccStore) GC(minActiveReadTS uint64) int {
	removed := 0
	for k, vs := range s.versions {
		// Keep the latest version <= minActiveReadTS plus all versions > minActiveReadTS.
		keepFrom := 0
		for i := 0; i < len(vs); i++ {
			if vs[i].ts <= minActiveReadTS {
				keepFrom = i
			}
		}
		if keepFrom > 0 {
			removed += keepFrom
			s.versions[k] = append([]version(nil), vs[keepFrom:]...)
		}
	}
	return removed
}

func main() {
	s := newMVCCStore()

	// Seed initial balances.
	t0 := s.Begin()
	t0.Put("alice", "100")
	t0.Put("bob", "50")
	if _, err := t0.Commit(); err != nil {
		panic(err)
	}

	// Start long-running snapshot reader tRead.
	tRead := s.Begin()

	// Concurrent writer t1 updates alice.
	t1 := s.Begin()
	t1.Put("alice", "80")
	t1.Put("bob", "70")

	// Concurrent writer t2 also tries to update alice.
	t2 := s.Begin()
	t2.Put("alice", "120")

	// t1 commits first -> succeeds.
	ts1, err := t1.Commit()
	if err != nil {
		panic(err)
	}

	// t2 must fail with write-write conflict.
	if _, err := t2.Commit(); err != errWriteConflict {
		panic(fmt.Sprintf("expected write conflict, got %v", err))
	}

	// Snapshot isolation: tRead still sees old values.
	if v, ok := tRead.Get("alice"); !ok || v != "100" {
		panic(fmt.Sprintf("snapshot violated for alice: %q %v", v, ok))
	}
	if v, ok := tRead.Get("bob"); !ok || v != "50" {
		panic(fmt.Sprintf("snapshot violated for bob: %q %v", v, ok))
	}

	// Non-conflicting concurrent write on disjoint key succeeds.
	t3 := s.Begin()
	t4 := s.Begin()
	t3.Put("charlie", "200")
	t4.Delete("bob")
	if _, err := t3.Commit(); err != nil {
		panic(err)
	}
	if _, err := t4.Commit(); err != nil {
		panic(err)
	}

	// Fresh reader sees latest committed state.
	t5 := s.Begin()
	if v, ok := t5.Get("alice"); !ok || v != "80" {
		panic("alice mismatch")
	}
	if _, ok := t5.Get("bob"); ok {
		panic("bob should be deleted")
	}
	if v, ok := t5.Get("charlie"); !ok || v != "200" {
		panic("charlie mismatch")
	}

	// Rollback discards uncommitted writes.
	t6 := s.Begin()
	t6.Put("alice", "999")
	if v, _ := t6.Get("alice"); v != "999" {
		panic("read-your-own-writes failed")
	}
	t6.Rollback()
	t7 := s.Begin()
	if v, _ := t7.Get("alice"); v != "80" {
		panic("rollback leaked writes")
	}

	// GC old versions below ts1.
	pruned := s.GC(ts1)
	if pruned == 0 {
		panic("expected GC to prune old versions")
	}

	fmt.Println("OK: projects/p031_mvcc_txn")
}
