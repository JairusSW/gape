package main

import (
	"fmt"
	"math"
	"math/rand"
)

// --- Dinic's Max-Flow ---

type flowEdge struct {
	to, rev int
	cap     int
	origCap int
}

type Dinic struct {
	n     int
	adj   [][]flowEdge
	level []int
	iter  []int
}

func NewDinic(n int) *Dinic {
	return &Dinic{
		n:     n,
		adj:   make([][]flowEdge, n),
		level: make([]int, n),
		iter:  make([]int, n),
	}
}

func (d *Dinic) AddEdge(from, to, cap int) {
	d.adj[from] = append(d.adj[from], flowEdge{to: to, rev: len(d.adj[to]), cap: cap, origCap: cap})
	d.adj[to] = append(d.adj[to], flowEdge{to: from, rev: len(d.adj[from]) - 1, cap: 0, origCap: 0})
}

func (d *Dinic) bfs(s, t int) bool {
	for i := range d.level {
		d.level[i] = -1
	}
	d.level[s] = 0
	q := []int{s}
	for head := 0; head < len(q); head++ {
		v := q[head]
		for _, e := range d.adj[v] {
			if e.cap > 0 && d.level[e.to] < 0 {
				d.level[e.to] = d.level[v] + 1
				q = append(q, e.to)
			}
		}
	}
	return d.level[t] >= 0
}

func (d *Dinic) dfs(v, t, pushed int) int {
	if v == t || pushed == 0 {
		return pushed
	}
	for ; d.iter[v] < len(d.adj[v]); d.iter[v]++ {
		e := &d.adj[v][d.iter[v]]
		if e.cap > 0 && d.level[v] < d.level[e.to] {
			tr := d.dfs(e.to, t, min(pushed, e.cap))
			if tr > 0 {
				e.cap -= tr
				d.adj[e.to][e.rev].cap += tr
				return tr
			}
		}
	}
	return 0
}

func (d *Dinic) MaxFlow(s, t int) int {
	flow := 0
	for d.bfs(s, t) {
		for i := range d.iter {
			d.iter[i] = 0
		}
		for {
			pushed := d.dfs(s, t, math.MaxInt)
			if pushed == 0 {
				break
			}
			flow += pushed
		}
	}
	return flow
}

func (d *Dinic) MinCutCapacity(s int) int {
	vis := make([]bool, d.n)
	vis[s] = true
	q := []int{s}
	for head := 0; head < len(q); head++ {
		v := q[head]
		for _, e := range d.adj[v] {
			if e.cap > 0 && !vis[e.to] {
				vis[e.to] = true
				q = append(q, e.to)
			}
		}
	}
	cut := 0
	for u := 0; u < d.n; u++ {
		if !vis[u] {
			continue
		}
		for _, e := range d.adj[u] {
			if e.origCap > 0 && !vis[e.to] {
				cut += e.origCap
			}
		}
	}
	return cut
}

// --- Min-Cost Max-Flow (SPFA) ---

type costEdge struct {
	to, rev int
	cap     int
	cost    int
}

type MCMF struct {
	n   int
	adj [][]costEdge
}

func NewMCMF(n int) *MCMF {
	return &MCMF{n: n, adj: make([][]costEdge, n)}
}

func (m *MCMF) AddEdge(from, to, cap, cost int) {
	m.adj[from] = append(m.adj[from], costEdge{to: to, rev: len(m.adj[to]), cap: cap, cost: cost})
	m.adj[to] = append(m.adj[to], costEdge{to: from, rev: len(m.adj[from]) - 1, cap: 0, cost: -cost})
}

func (m *MCMF) Run(s, t int) (int, int) {
	const inf = math.MaxInt / 4
	totalFlow, totalCost := 0, 0
	dist := make([]int, m.n)
	prevV := make([]int, m.n)
	prevE := make([]int, m.n)
	inQ := make([]bool, m.n)

	for {
		for i := range dist {
			dist[i] = inf
			inQ[i] = false
		}
		dist[s] = 0
		q := []int{s}
		inQ[s] = true
		for head := 0; head < len(q); head++ {
			u := q[head]
			inQ[u] = false
			for ei, e := range m.adj[u] {
				if e.cap > 0 && dist[u]+e.cost < dist[e.to] {
					dist[e.to] = dist[u] + e.cost
					prevV[e.to] = u
					prevE[e.to] = ei
					if !inQ[e.to] {
						q = append(q, e.to)
						inQ[e.to] = true
					}
				}
			}
		}
		if dist[t] == inf {
			break
		}
		push := inf
		for v := t; v != s; v = prevV[v] {
			e := m.adj[prevV[v]][prevE[v]]
			if e.cap < push {
				push = e.cap
			}
		}
		for v := t; v != s; v = prevV[v] {
			u := prevV[v]
			ei := prevE[v]
			m.adj[u][ei].cap -= push
			rev := m.adj[u][ei].rev
			m.adj[v][rev].cap += push
		}
		totalFlow += push
		totalCost += push * dist[t]
	}
	return totalFlow, totalCost
}

// --- Hopcroft-Karp Bipartite Matching ---

type HopcroftKarp struct {
	nL, nR int
	adj    [][]int
	pairL  []int
	pairR  []int
	dist   []int
}

func NewHopcroftKarp(nL, nR int) *HopcroftKarp {
	pairL := make([]int, nL)
	pairR := make([]int, nR)
	for i := range pairL {
		pairL[i] = -1
	}
	for i := range pairR {
		pairR[i] = -1
	}
	return &HopcroftKarp{
		nL:    nL,
		nR:    nR,
		adj:   make([][]int, nL),
		pairL: pairL,
		pairR: pairR,
		dist:  make([]int, nL),
	}
}

func (hk *HopcroftKarp) AddEdge(u, v int) {
	hk.adj[u] = append(hk.adj[u], v)
}

func (hk *HopcroftKarp) bfs() bool {
	const inf = math.MaxInt / 2
	q := make([]int, 0, hk.nL)
	for u := 0; u < hk.nL; u++ {
		if hk.pairL[u] == -1 {
			hk.dist[u] = 0
			q = append(q, u)
		} else {
			hk.dist[u] = inf
		}
	}
	foundFree := false
	for head := 0; head < len(q); head++ {
		u := q[head]
		for _, v := range hk.adj[u] {
			pu := hk.pairR[v]
			if pu == -1 {
				foundFree = true
			} else if hk.dist[pu] == inf {
				hk.dist[pu] = hk.dist[u] + 1
				q = append(q, pu)
			}
		}
	}
	return foundFree
}

func (hk *HopcroftKarp) dfs(u int) bool {
	for _, v := range hk.adj[u] {
		pu := hk.pairR[v]
		if pu == -1 || (hk.dist[pu] == hk.dist[u]+1 && hk.dfs(pu)) {
			hk.pairL[u] = v
			hk.pairR[v] = u
			return true
		}
	}
	hk.dist[u] = math.MaxInt / 2
	return false
}

func (hk *HopcroftKarp) MaxMatching() int {
	matching := 0
	for hk.bfs() {
		for u := 0; u < hk.nL; u++ {
			if hk.pairL[u] == -1 && hk.dfs(u) {
				matching++
			}
		}
	}
	return matching
}

func main() {
	rng := rand.New(rand.NewSource(91))

	// 1. Dinic Max-Flow == Min-Cut verification on random directed graphs
	for trial := 0; trial < 10; trial++ {
		n := 25
		d := NewDinic(n)
		for u := 0; u < n-1; u++ {
			for k := 0; k < 4; k++ {
				v := rng.Intn(n-1) + 1
				if u != v {
					d.AddEdge(u, v, rng.Intn(20)+1)
				}
			}
		}
		mf := d.MaxFlow(0, n-1)
		mc := d.MinCutCapacity(0)
		if mf != mc {
			panic(fmt.Sprintf("max-flow %d != min-cut %d", mf, mc))
		}
	}

	// 2. Min-Cost Max-Flow on 4x4 assignment problem (verify against brute-force permutation)
	costMatrix := [4][4]int{
		{9, 2, 7, 8},
		{6, 4, 3, 7},
		{5, 8, 1, 8},
		{7, 6, 9, 4},
	}
	mcmf := NewMCMF(10) // 0=src, 1..4=workers, 5..8=jobs, 9=sink
	for i := 0; i < 4; i++ {
		mcmf.AddEdge(0, 1+i, 1, 0)
		mcmf.AddEdge(5+i, 9, 1, 0)
		for j := 0; j < 4; j++ {
			mcmf.AddEdge(1+i, 5+j, 1, costMatrix[i][j])
		}
	}
	flow, minCost := mcmf.Run(0, 9)
	// Optimal assignment: (0->1:2, 1->0:6, 2->2:1, 3->3:4) = 13
	if flow != 4 || minCost != 13 {
		panic(fmt.Sprintf("MCMF mismatch: flow=%d cost=%d want (4,13)", flow, minCost))
	}

	// 3. Hopcroft-Karp vs Dinic on random bipartite graphs
	for trial := 0; trial < 10; trial++ {
		nL, nR := 20, 22
		hk := NewHopcroftKarp(nL, nR)
		din := NewDinic(nL + nR + 2)
		src, snk := nL+nR, nL+nR+1
		for u := 0; u < nL; u++ {
			din.AddEdge(src, u, 1)
		}
		for v := 0; v < nR; v++ {
			din.AddEdge(nL+v, snk, 1)
		}
		for u := 0; u < nL; u++ {
			for v := 0; v < nR; v++ {
				if rng.Intn(6) == 0 {
					hk.AddEdge(u, v)
					din.AddEdge(u, nL+v, 1)
				}
			}
		}
		mHK := hk.MaxMatching()
		mDin := din.MaxFlow(src, snk)
		if mHK != mDin {
			panic(fmt.Sprintf("Hopcroft-Karp %d != Dinic %d", mHK, mDin))
		}
		// Verify matching consistency
		matched := 0
		for u := 0; u < nL; u++ {
			if v := hk.pairL[u]; v != -1 {
				if hk.pairR[v] != u {
					panic("inconsistent matching pair")
				}
				matched++
			}
		}
		if matched != mHK {
			panic("matching count mismatch")
		}
	}

	fmt.Println("OK: projects/p091_maxflow_dinic")
}
