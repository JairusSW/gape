package main

import (
	"fmt"
)

type role int

const (
	follower role = iota
	candidate
	leader
)

type logEntry struct {
	term int
	cmd  string
}

type raftMsg struct {
	from         int
	to           int
	kind         string // "rv", "rv_resp", "ae", "ae_resp"
	term         int
	lastLogIdx   int
	lastLogTerm  int
	voteGranted  bool
	prevLogIdx   int
	prevLogTerm  int
	entries      []logEntry
	leaderCommit int
	success      bool
	matchIdx     int
}

type raftNode struct {
	id              int
	peers           []int
	state           role
	currentTerm     int
	votedFor        int
	log             []logEntry // 1-indexed via dummy entry at index 0
	commitIndex     int
	lastApplied     int
	applied         []string
	nextIndex       map[int]int
	matchIndex      map[int]int
	votes           map[int]bool
	electionTick    int
	electionTimeout int
	heartbeatTick   int
}

func newRaftNode(id int, peers []int, timeout int) *raftNode {
	return &raftNode{
		id:              id,
		peers:           peers,
		state:           follower,
		votedFor:        -1,
		log:             []logEntry{{term: 0}},
		nextIndex:       make(map[int]int),
		matchIndex:      make(map[int]int),
		votes:           make(map[int]bool),
		electionTimeout: timeout,
	}
}

func (n *raftNode) lastIdx() int  { return len(n.log) - 1 }
func (n *raftNode) lastTerm() int { return n.log[len(n.log)-1].term }

func (n *raftNode) becomeFollower(term int) {
	n.state = follower
	n.currentTerm = term
	n.votedFor = -1
	n.electionTick = 0
}

func (n *raftNode) tick() []raftMsg {
	var out []raftMsg
	if n.state == leader {
		n.heartbeatTick++
		if n.heartbeatTick >= 2 {
			n.heartbeatTick = 0
			out = append(out, n.broadcastAppend()...)
		}
		return out
	}
	n.electionTick++
	if n.electionTick >= n.electionTimeout {
		n.electionTick = 0
		n.state = candidate
		n.currentTerm++
		n.votedFor = n.id
		n.votes = map[int]bool{n.id: true}
		for _, p := range n.peers {
			if p == n.id {
				continue
			}
			out = append(out, raftMsg{
				from:        n.id,
				to:          p,
				kind:        "rv",
				term:        n.currentTerm,
				lastLogIdx:  n.lastIdx(),
				lastLogTerm: n.lastTerm(),
			})
		}
	}
	return out
}

func (n *raftNode) broadcastAppend() []raftMsg {
	var out []raftMsg
	for _, p := range n.peers {
		if p == n.id {
			continue
		}
		ni := n.nextIndex[p]
		if ni < 1 {
			ni = 1
		}
		prevIdx := ni - 1
		prevTerm := n.log[prevIdx].term
		var ents []logEntry
		if ni < len(n.log) {
			ents = append([]logEntry(nil), n.log[ni:]...)
		}
		out = append(out, raftMsg{
			from:         n.id,
			to:           p,
			kind:         "ae",
			term:         n.currentTerm,
			prevLogIdx:   prevIdx,
			prevLogTerm:  prevTerm,
			entries:      ents,
			leaderCommit: n.commitIndex,
		})
	}
	return out
}

func (n *raftNode) propose(cmd string) ([]raftMsg, bool) {
	if n.state != leader {
		return nil, false
	}
	n.log = append(n.log, logEntry{term: n.currentTerm, cmd: cmd})
	n.matchIndex[n.id] = n.lastIdx()
	return n.broadcastAppend(), true
}

func (n *raftNode) handle(m raftMsg) []raftMsg {
	if m.term > n.currentTerm {
		n.becomeFollower(m.term)
	}
	switch m.kind {
	case "rv":
		grant := false
		if m.term >= n.currentTerm && (n.votedFor == -1 || n.votedFor == m.from) {
			upToDate := m.lastLogTerm > n.lastTerm() || (m.lastLogTerm == n.lastTerm() && m.lastLogIdx >= n.lastIdx())
			if upToDate {
				n.votedFor = m.from
				n.electionTick = 0
				grant = true
			}
		}
		return []raftMsg{{from: n.id, to: m.from, kind: "rv_resp", term: n.currentTerm, voteGranted: grant}}
	case "rv_resp":
		if n.state == candidate && m.term == n.currentTerm && m.voteGranted {
			n.votes[m.from] = true
			if len(n.votes)*2 > len(n.peers) {
				n.state = leader
				n.heartbeatTick = 0
				for _, p := range n.peers {
					n.nextIndex[p] = len(n.log)
					n.matchIndex[p] = 0
				}
				n.matchIndex[n.id] = n.lastIdx()
				return n.broadcastAppend()
			}
		}
	case "ae":
		if m.term < n.currentTerm {
			return []raftMsg{{from: n.id, to: m.from, kind: "ae_resp", term: n.currentTerm, success: false}}
		}
		n.state = follower
		n.electionTick = 0
		if m.prevLogIdx >= len(n.log) || n.log[m.prevLogIdx].term != m.prevLogTerm {
			return []raftMsg{{from: n.id, to: m.from, kind: "ae_resp", term: n.currentTerm, success: false}}
		}
		// Truncate conflicting entries and append new ones.
		idx := m.prevLogIdx + 1
		for i, e := range m.entries {
			pos := idx + i
			if pos < len(n.log) {
				if n.log[pos].term != e.term {
					n.log = append(n.log[:pos], m.entries[i:]...)
					break
				}
			} else {
				n.log = append(n.log, m.entries[i:]...)
				break
			}
		}
		if m.leaderCommit > n.commitIndex {
			if m.leaderCommit < n.lastIdx() {
				n.commitIndex = m.leaderCommit
			} else {
				n.commitIndex = n.lastIdx()
			}
			n.applyCommitted()
		}
		return []raftMsg{{from: n.id, to: m.from, kind: "ae_resp", term: n.currentTerm, success: true, matchIdx: n.lastIdx()}}
	case "ae_resp":
		if n.state != leader || m.term != n.currentTerm {
			return nil
		}
		if m.success {
			if m.matchIdx > n.matchIndex[m.from] {
				n.matchIndex[m.from] = m.matchIdx
				n.nextIndex[m.from] = m.matchIdx + 1
			}
			for ci := n.lastIdx(); ci > n.commitIndex; ci-- {
				if n.log[ci].term != n.currentTerm {
					continue
				}
				cnt := 0
				for _, p := range n.peers {
					if n.matchIndex[p] >= ci {
						cnt++
					}
				}
				if cnt*2 > len(n.peers) {
					n.commitIndex = ci
					n.applyCommitted()
					break
				}
			}
		} else if n.nextIndex[m.from] > 1 {
			n.nextIndex[m.from]--
		}
	}
	return nil
}

func (n *raftNode) applyCommitted() {
	for n.lastApplied < n.commitIndex {
		n.lastApplied++
		n.applied = append(n.applied, n.log[n.lastApplied].cmd)
	}
}

type cluster struct {
	nodes     []*raftNode
	partition map[int]int // nodeID -> partition group
	queue     []raftMsg
}

func newCluster(n int) *cluster {
	peers := make([]int, n)
	for i := 0; i < n; i++ {
		peers[i] = i
	}
	nodes := make([]*raftNode, n)
	part := make(map[int]int)
	for i := 0; i < n; i++ {
		nodes[i] = newRaftNode(i, peers, 5+i*3)
		part[i] = 0
	}
	return &cluster{nodes: nodes, partition: part}
}

func (c *cluster) step(ticks int) {
	for t := 0; t < ticks; t++ {
		for _, n := range c.nodes {
			c.queue = append(c.queue, n.tick()...)
		}
		for len(c.queue) > 0 {
			m := c.queue[0]
			c.queue = c.queue[1:]
			if c.partition[m.from] != c.partition[m.to] {
				continue // dropped across partition
			}
			c.queue = append(c.queue, c.nodes[m.to].handle(m)...)
		}
	}
}

func (c *cluster) findLeader(group int) *raftNode {
	var found *raftNode
	for _, n := range c.nodes {
		if c.partition[n.id] == group && n.state == leader {
			if found == nil || n.currentTerm > found.currentTerm {
				found = n
			}
		}
	}
	return found
}

func main() {
	cl := newCluster(5)
	cl.step(30)

	ldr := cl.findLeader(0)
	if ldr == nil {
		panic("no leader elected initially")
	}

	// Propose commands before partition.
	for i := 1; i <= 3; i++ {
		msgs, ok := ldr.propose(fmt.Sprintf("cmd-%d", i))
		if !ok {
			panic("propose failed")
		}
		cl.queue = append(cl.queue, msgs...)
		cl.step(4)
	}

	// Partition: isolate old leader + 1 follower into group 1, majority (3 nodes) into group 0.
	isolated := ldr.id
	other := (isolated + 1) % 5
	cl.partition[isolated] = 1
	cl.partition[other] = 1

	// Old leader tries to propose (should NOT commit in minority).
	msgs, _ := ldr.propose("stale-cmd")
	cl.queue = append(cl.queue, msgs...)
	cl.step(40)

	newLdr := cl.findLeader(0)
	if newLdr == nil || newLdr.id == isolated {
		panic("majority partition failed to elect new leader")
	}
	for i := 4; i <= 6; i++ {
		ms, ok := newLdr.propose(fmt.Sprintf("cmd-%d", i))
		if !ok {
			panic("new leader propose failed")
		}
		cl.queue = append(cl.queue, ms...)
		cl.step(4)
	}

	// Heal partition and let logs converge.
	for i := 0; i < 5; i++ {
		cl.partition[i] = 0
	}
	cl.step(40)

	want := []string{"cmd-1", "cmd-2", "cmd-3", "cmd-4", "cmd-5", "cmd-6"}
	for _, n := range cl.nodes {
		if len(n.applied) != len(want) {
			panic(fmt.Sprintf("node %d applied %v, want %v", n.id, n.applied, want))
		}
		for i := range want {
			if n.applied[i] != want[i] {
				panic(fmt.Sprintf("node %d mismatch at %d: %q != %q", n.id, i, n.applied[i], want[i]))
			}
		}
	}

	fmt.Println("OK: projects/p034_raft_sim")
}
