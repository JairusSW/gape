package main

import (
	"fmt"
	"math/rand"
)

type memberState int

const (
	stateAlive memberState = iota
	stateSuspect
	stateDead
)

type memberInfo struct {
	id          int
	state       memberState
	incarnation int
	suspectTick int
}

type swimMsg struct {
	from        int
	to          int
	kind        string // "ping", "ack", "ping_req"
	target      int
	gossip      []memberInfo
}

type swimNode struct {
	id          int
	alive       bool
	incarnation int
	members     map[int]memberInfo
	pendingAck  map[int]bool
	probeIdx    int
	suspectTTL  int
}

func newSwimNode(id, n int) *swimNode {
	m := make(map[int]memberInfo, n)
	for i := 0; i < n; i++ {
		m[i] = memberInfo{id: i, state: stateAlive, incarnation: 1}
	}
	return &swimNode{
		id:          id,
		alive:       true,
		incarnation: 1,
		members:     m,
		pendingAck:  make(map[int]bool),
		suspectTTL:  4,
	}
}

func (s *swimNode) mergeGossip(updates []memberInfo, now int) {
	for _, u := range updates {
		if u.id == s.id {
			if u.state == stateSuspect && u.incarnation >= s.incarnation {
				// Refute suspicion by bumping incarnation.
				s.incarnation = u.incarnation + 1
				s.members[s.id] = memberInfo{id: s.id, state: stateAlive, incarnation: s.incarnation}
			}
			continue
		}
		cur, ok := s.members[u.id]
		if !ok || u.incarnation > cur.incarnation || (u.incarnation == cur.incarnation && u.state > cur.state) {
			if u.state == stateSuspect && cur.state != stateSuspect {
				u.suspectTick = now
			}
			s.members[u.id] = u
		}
	}
}

func (s *swimNode) gossipSnapshot() []memberInfo {
	out := make([]memberInfo, 0, len(s.members))
	for _, info := range s.members {
		out = append(out, info)
	}
	return out
}

func (s *swimNode) probeStep(n int, now int, rng *rand.Rand) []swimMsg {
	if !s.alive {
		return nil
	}
	// Promote expired suspects to dead.
	for id, info := range s.members {
		if id != s.id && info.state == stateSuspect && now-info.suspectTick >= s.suspectTTL {
			info.state = stateDead
			s.members[id] = info
		}
	}

	// Mark unacknowledged probes from previous round as suspect.
	for target := range s.pendingAck {
		info := s.members[target]
		if info.state == stateAlive {
			info.state = stateSuspect
			info.suspectTick = now
			s.members[target] = info
		}
		delete(s.pendingAck, target)
	}

	// Pick next non-dead peer to probe.
	target := -1
	for tries := 0; tries < n; tries++ {
		cand := (s.probeIdx + tries) % n
		if cand != s.id && s.members[cand].state != stateDead {
			target = cand
			s.probeIdx = (cand + 1) % n
			break
		}
	}
	if target == -1 {
		return nil
	}
	s.pendingAck[target] = true
	snap := s.gossipSnapshot()
	msgs := []swimMsg{{from: s.id, to: target, kind: "ping", target: target, gossip: snap}}

	// Also pick up to 2 indirect probers (SWIM ping-req).
	for k := 0; k < 2; k++ {
		helper := rng.Intn(n)
		if helper != s.id && helper != target && s.members[helper].state == stateAlive {
			msgs = append(msgs, swimMsg{from: s.id, to: helper, kind: "ping_req", target: target, gossip: snap})
		}
	}
	return msgs
}

func (s *swimNode) handle(m swimMsg, now int) []swimMsg {
	if !s.alive {
		return nil
	}
	s.mergeGossip(m.gossip, now)
	switch m.kind {
	case "ping":
		return []swimMsg{{from: s.id, to: m.from, kind: "ack", target: s.id, gossip: s.gossipSnapshot()}}
	case "ping_req":
		return []swimMsg{{from: m.from, to: m.target, kind: "ping", target: m.target, gossip: s.gossipSnapshot()}}
	case "ack":
		delete(s.pendingAck, m.target)
	}
	return nil
}

func main() {
	const numNodes = 8
	rng := rand.New(rand.NewSource(42))
	nodes := make([]*swimNode, numNodes)
	for i := 0; i < numNodes; i++ {
		nodes[i] = newSwimNode(i, numNodes)
	}

	deliver := func(msgs []swimMsg, now int, dropProb float64) {
		q := msgs
		for len(q) > 0 {
			m := q[0]
			q = q[1:]
			if rng.Float64() < dropProb {
				continue // simulated packet loss
			}
			resp := nodes[m.to].handle(m, now)
			q = append(q, resp...)
		}
	}

	// Run 15 healthy rounds with 5% packet loss.
	for tick := 1; tick <= 15; tick++ {
		var batch []swimMsg
		for _, nd := range nodes {
			batch = append(batch, nd.probeStep(numNodes, tick, rng)...)
		}
		deliver(batch, tick, 0.05)
	}

	// Verify no healthy node was wrongly marked dead.
	for _, nd := range nodes {
		for id, info := range nd.members {
			if info.state == stateDead {
				panic(fmt.Sprintf("false positive: node %d thinks %d is dead", nd.id, id))
			}
		}
	}

	// Crash nodes 2 and 6.
	nodes[2].alive = false
	nodes[6].alive = false

	// Run 40 rounds; failure detection + gossip dissemination should mark 2 and 6 dead everywhere.
	for tick := 16; tick <= 55; tick++ {
		var batch []swimMsg
		for _, nd := range nodes {
			batch = append(batch, nd.probeStep(numNodes, tick, rng)...)
		}
		deliver(batch, tick, 0.05)
	}

	for _, nd := range nodes {
		if !nd.alive {
			continue
		}
		if nd.members[2].state != stateDead {
			panic(fmt.Sprintf("node %d did not detect node 2 dead", nd.id))
		}
		if nd.members[6].state != stateDead {
			panic(fmt.Sprintf("node %d did not detect node 6 dead", nd.id))
		}
		for id := 0; id < numNodes; id++ {
			if id == 2 || id == 6 {
				continue
			}
			if nd.members[id].state != stateAlive {
				panic(fmt.Sprintf("node %d thinks live node %d is %v", nd.id, id, nd.members[id].state))
			}
		}
	}

	fmt.Println("OK: projects/p035_gossip_swim")
}
