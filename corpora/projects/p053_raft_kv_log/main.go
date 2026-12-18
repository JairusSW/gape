package main

import (
	"fmt"
)

type kvCmd struct {
	op  string // "put" or "del"
	key string
	val string
}

type rsmEntry struct {
	index int
	term  int
	cmd   kvCmd
}

type rsmSnapshot struct {
	lastIncludedIndex int
	lastIncludedTerm  int
	data              map[string]string
}

type kvReplica struct {
	id            int
	term          int
	snapIndex     int
	snapTerm      int
	log           []rsmEntry // log[0] is at global index snapIndex+1
	commitIndex   int
	lastApplied   int
	state         map[string]string
	snapThreshold int
	snapCount     int
}

func newKVReplica(id, snapThreshold int) *kvReplica {
	return &kvReplica{
		id:            id,
		term:          1,
		state:         make(map[string]string),
		snapThreshold: snapThreshold,
	}
}

func (r *kvReplica) lastIndex() int {
	return r.snapIndex + len(r.log)
}

func (r *kvReplica) appendEntry(e rsmEntry) {
	if e.index <= r.snapIndex {
		return
	}
	rel := e.index - r.snapIndex - 1
	if rel < len(r.log) {
		r.log[rel] = e
	} else {
		r.log = append(r.log, e)
	}
}

func (r *kvReplica) applyTo(target int) {
	for r.lastApplied < target {
		r.lastApplied++
		rel := r.lastApplied - r.snapIndex - 1
		cmd := r.log[rel].cmd
		switch cmd.op {
		case "put":
			r.state[cmd.key] = cmd.val
		case "del":
			delete(r.state, cmd.key)
		}
	}
	if len(r.log) >= r.snapThreshold && r.lastApplied > r.snapIndex {
		r.compact()
	}
}

func (r *kvReplica) compact() {
	cutRel := r.lastApplied - r.snapIndex
	r.snapTerm = r.log[cutRel-1].term
	r.snapIndex = r.lastApplied
	r.log = append([]rsmEntry(nil), r.log[cutRel:]...)
	r.snapCount++
}

func (r *kvReplica) makeSnapshot() rsmSnapshot {
	cp := make(map[string]string, len(r.state))
	for k, v := range r.state {
		cp[k] = v
	}
	return rsmSnapshot{
		lastIncludedIndex: r.snapIndex,
		lastIncludedTerm:  r.snapTerm,
		data:              cp,
	}
}

func (r *kvReplica) installSnapshot(s rsmSnapshot) {
	if s.lastIncludedIndex <= r.snapIndex {
		return
	}
	r.snapIndex = s.lastIncludedIndex
	r.snapTerm = s.lastIncludedTerm
	r.lastApplied = s.lastIncludedIndex
	r.commitIndex = s.lastIncludedIndex
	r.log = nil
	r.state = make(map[string]string, len(s.data))
	for k, v := range s.data {
		r.state[k] = v
	}
}

type replicatedKV struct {
	replicas []*kvReplica
	leader   int
	online   []bool
}

func newReplicatedKV(n, snapThresh int) *replicatedKV {
	reps := make([]*kvReplica, n)
	on := make([]bool, n)
	for i := 0; i < n; i++ {
		reps[i] = newKVReplica(i, snapThresh)
		on[i] = true
	}
	return &replicatedKV{replicas: reps, leader: 0, online: on}
}

func (c *replicatedKV) Propose(cmd kvCmd) error {
	ldr := c.replicas[c.leader]
	if !c.online[c.leader] {
		return fmt.Errorf("leader offline")
	}
	idx := ldr.lastIndex() + 1
	ent := rsmEntry{index: idx, term: ldr.term, cmd: cmd}
	ldr.appendEntry(ent)

	acks := 1
	for i, r := range c.replicas {
		if i == c.leader || !c.online[i] {
			continue
		}
		// If follower lags behind leader's compacted snapshot, install snapshot first.
		if r.lastIndex() < ldr.snapIndex {
			r.installSnapshot(ldr.makeSnapshot())
		}
		// Catch up any missing log entries.
		for _, le := range ldr.log {
			if le.index > r.lastIndex() {
				r.appendEntry(le)
			}
		}
		acks++
	}
	if acks*2 <= len(c.replicas) {
		return fmt.Errorf("no quorum")
	}
	ldr.commitIndex = idx
	ldr.applyTo(idx)
	for i, r := range c.replicas {
		if i != c.leader && c.online[i] {
			r.commitIndex = idx
			r.applyTo(idx)
		}
	}
	return nil
}

// Linearizable ReadIndex: leader confirms quorum heartbeat and reads at commitIndex.
func (c *replicatedKV) LinearizableGet(key string) (string, bool, error) {
	if !c.online[c.leader] {
		return "", false, fmt.Errorf("leader offline")
	}
	quorum := 0
	for i := range c.replicas {
		if c.online[i] {
			quorum++
		}
	}
	if quorum*2 <= len(c.replicas) {
		return "", false, fmt.Errorf("quorum lost for linearizable read")
	}
	ldr := c.replicas[c.leader]
	ldr.applyTo(ldr.commitIndex)
	v, ok := ldr.state[key]
	return v, ok, nil
}

func main() {
	kv := newReplicatedKV(3, 10)
	ref := make(map[string]string)

	// Take replica 2 offline while leader commits 25 operations (triggering snapshots).
	kv.online[2] = false
	for i := 0; i < 25; i++ {
		k := fmt.Sprintf("k%02d", i%12)
		v := fmt.Sprintf("v%02d", i)
		if err := kv.Propose(kvCmd{op: "put", key: k, val: v}); err != nil {
			panic(err)
		}
		ref[k] = v
	}
	if err := kv.Propose(kvCmd{op: "del", key: "k00"}); err != nil {
		panic(err)
	}
	delete(ref, "k00")

	if kv.replicas[0].snapCount < 2 {
		panic(fmt.Sprintf("expected >=2 log compactions, got %d", kv.replicas[0].snapCount))
	}

	// Bring replica 2 back online and issue one more write -> snapshot install + catch-up.
	kv.online[2] = true
	if err := kv.Propose(kvCmd{op: "put", key: "final", val: "yes"}); err != nil {
		panic(err)
	}
	ref["final"] = "yes"

	// All 3 replicas must have identical state matching ref.
	for _, r := range kv.replicas {
		if len(r.state) != len(ref) {
			panic(fmt.Sprintf("replica %d state size %d != %d", r.id, len(r.state), len(ref)))
		}
		for k, want := range ref {
			if r.state[k] != want {
				panic(fmt.Sprintf("replica %d key %s: got %q want %q", r.id, k, r.state[k], want))
			}
		}
	}

	// Verify linearizable read succeeds with quorum and fails when quorum is lost.
	if v, ok, err := kv.LinearizableGet("final"); err != nil || !ok || v != "yes" {
		panic("linearizable read failed")
	}
	kv.online[1] = false
	kv.online[2] = false
	if _, _, err := kv.LinearizableGet("final"); err == nil {
		panic("linearizable read must fail without quorum")
	}

	fmt.Println("OK: projects/p053_raft_kv_log")
}
