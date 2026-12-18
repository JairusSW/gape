package main

import (
	"fmt"
	"sort"
)

type ordering int

const (
	ordEqual ordering = iota
	ordBefore
	ordAfter
	ordConcurrent
)

type vclock map[string]uint64

func newVClock() vclock { return make(vclock) }

func (vc vclock) Clone() vclock {
	cp := make(vclock, len(vc))
	for k, v := range vc {
		cp[k] = v
	}
	return cp
}

func (vc vclock) Increment(node string) {
	vc[node]++
}

func (vc vclock) Merge(other vclock) vclock {
	out := vc.Clone()
	for k, v := range other {
		if v > out[k] {
			out[k] = v
		}
	}
	return out
}

func (vc vclock) Compare(other vclock) ordering {
	less := false
	greater := false
	keys := make(map[string]struct{}, len(vc)+len(other))
	for k := range vc {
		keys[k] = struct{}{}
	}
	for k := range other {
		keys[k] = struct{}{}
	}
	for k := range keys {
		a, b := vc[k], other[k]
		if a < b {
			less = true
		} else if a > b {
			greater = true
		}
	}
	switch {
	case !less && !greater:
		return ordEqual
	case less && !greater:
		return ordBefore
	case greater && !less:
		return ordAfter
	default:
		return ordConcurrent
	}
}

type versionedVal struct {
	val   string
	clock vclock
}

// Replicated KV entry holding siblings when concurrent writes occur.
type replicaStore struct {
	nodeID string
	data   map[string][]versionedVal
}

func newReplicaStore(id string) *replicaStore {
	return &replicaStore{nodeID: id, data: make(map[string][]versionedVal)}
}

func (r *replicaStore) Put(key, val string, ctx vclock) versionedVal {
	c := ctx.Clone()
	c.Increment(r.nodeID)
	vv := versionedVal{val: val, clock: c}
	r.absorb(key, vv)
	return vv
}

func (r *replicaStore) absorb(key string, incoming versionedVal) {
	existing := r.data[key]
	kept := make([]versionedVal, 0, len(existing)+1)
	dominated := false
	for _, cur := range existing {
		switch cur.clock.Compare(incoming.clock) {
		case ordBefore:
			// Existing is causally older; drop it.
		case ordAfter, ordEqual:
			// Incoming is causally older or identical; keep existing.
			kept = append(kept, cur)
			dominated = true
		case ordConcurrent:
			kept = append(kept, cur)
		}
	}
	if !dominated {
		kept = append(kept, incoming)
	}
	r.data[key] = kept
}

func (r *replicaStore) SyncFrom(other *replicaStore) {
	for k, siblings := range other.data {
		for _, s := range siblings {
			r.absorb(k, versionedVal{val: s.val, clock: s.clock.Clone()})
		}
	}
}

// Deterministic conflict resolver: merges sibling values in sorted order with merged clock.
func (r *replicaStore) Resolve(key string) (string, vclock) {
	siblings := r.data[key]
	if len(siblings) == 0 {
		return "", newVClock()
	}
	vals := make([]string, len(siblings))
	merged := newVClock()
	for i, s := range siblings {
		vals[i] = s.val
		merged = merged.Merge(s.clock)
	}
	sort.Strings(vals)
	resolved := vals[0]
	for i := 1; i < len(vals); i++ {
		resolved += "+" + vals[i]
	}
	merged.Increment(r.nodeID)
	r.data[key] = []versionedVal{{val: resolved, clock: merged}}
	return resolved, merged
}

func main() {
	rA := newReplicaStore("A")
	rB := newReplicaStore("B")
	rC := newReplicaStore("C")

	// Initial write on A, synced to B and C.
	v1 := rA.Put("cart", "apples", newVClock())
	rB.SyncFrom(rA)
	rC.SyncFrom(rA)

	// Causal update on B after seeing v1.
	v2 := rB.Put("cart", "apples,bananas", v1.clock)
	if v1.clock.Compare(v2.clock) != ordBefore {
		panic("v1 must be causally before v2")
	}

	// Concurrent update on C from v1 (without seeing v2).
	v3 := rC.Put("cart", "apples,cherries", v1.clock)
	if v2.clock.Compare(v3.clock) != ordConcurrent {
		panic("v2 and v3 must be concurrent")
	}

	// Sync B and C into A -> A must detect 2 conflicting siblings.
	rA.SyncFrom(rB)
	rA.SyncFrom(rC)
	if len(rA.data["cart"]) != 2 {
		panic(fmt.Sprintf("expected 2 siblings on A, got %d", len(rA.data["cart"])))
	}

	// Deterministic resolution on A dominates both v2 and v3.
	resolved, resClock := rA.Resolve("cart")
	if resolved != "apples,bananas+apples,cherries" {
		panic(fmt.Sprintf("unexpected resolved value: %q", resolved))
	}
	if resClock.Compare(v2.clock) != ordAfter || resClock.Compare(v3.clock) != ordAfter {
		panic("resolved clock must causally dominate both siblings")
	}

	// Sync resolved state back to B and C -> all replicas converge to single value.
	rB.SyncFrom(rA)
	rC.SyncFrom(rA)
	for _, r := range []*replicaStore{rA, rB, rC} {
		if len(r.data["cart"]) != 1 || r.data["cart"][0].val != resolved {
			panic(fmt.Sprintf("replica %s did not converge", r.nodeID))
		}
	}

	fmt.Println("OK: projects/p037_vector_clock")
}
