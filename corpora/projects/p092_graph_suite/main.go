package main

import (
	"container/heap"
	"fmt"
	"math"
	"sort"
)

// --- Tarjan Strongly Connected Components ---

func tarjanSCC(n int, adj [][]int) [][]int {
	index := 0
	disc := make([]int, n)
	low := make([]int, n)
	onStack := make([]bool, n)
	for i := range disc {
		disc[i] = -1
	}
	var stack []int
	var sccs [][]int

	var dfs func(u int)
	dfs = func(u int) {
		disc[u] = index
		low[u] = index
		index++
		stack = append(stack, u)
		onStack[u] = true

		for _, v := range adj[u] {
			if disc[v] == -1 {
				dfs(v)
				if low[v] < low[u] {
					low[u] = low[v]
				}
			} else if onStack[v] && disc[v] < low[u] {
				low[u] = disc[v]
			}
		}

		if low[u] == disc[u] {
			var comp []int
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				comp = append(comp, w)
				if w == u {
					break
				}
			}
			sort.Ints(comp)
			sccs = append(sccs, comp)
		}
	}

	for i := 0; i < n; i++ {
		if disc[i] == -1 {
			dfs(i)
		}
	}
	return sccs
}

// --- Tarjan Bridges & Articulation Points ---

type edgePair struct{ u, v int }

func bridgesAndArticulation(n int, adj [][]int) ([]edgePair, []int) {
	timer := 0
	disc := make([]int, n)
	low := make([]int, n)
	isArt := make([]bool, n)
	for i := range disc {
		disc[i] = -1
	}
	var bridges []edgePair

	var dfs func(u, parent int)
	dfs = func(u, parent int) {
		disc[u] = timer
		low[u] = timer
		timer++
		children := 0

		for _, v := range adj[u] {
			if v == parent {
				continue
			}
			if disc[v] == -1 {
				children++
				dfs(v, u)
				if low[v] < low[u] {
					low[u] = low[v]
				}
				if low[v] > disc[u] {
					a, b := u, v
					if a > b {
						a, b = b, a
					}
					bridges = append(bridges, edgePair{a, b})
				}
				if parent != -1 && low[v] >= disc[u] {
					isArt[u] = true
				}
			} else if disc[v] < low[u] {
				low[u] = disc[v]
			}
		}
		if parent == -1 && children > 1 {
			isArt[u] = true
		}
	}

	for i := 0; i < n; i++ {
		if disc[i] == -1 {
			dfs(i, -1)
		}
	}
	sort.Slice(bridges, func(i, j int) bool {
		if bridges[i].u != bridges[j].u {
			return bridges[i].u < bridges[j].u
		}
		return bridges[i].v < bridges[j].v
	})
	var arts []int
	for i, ok := range isArt {
		if ok {
			arts = append(arts, i)
		}
	}
	return bridges, arts
}

// --- Kruskal MST ---

type wEdge struct {
	u, v, w int
}

type dsu struct {
	p, r []int
}

func newDSU(n int) *dsu {
	p := make([]int, n)
	for i := range p {
		p[i] = i
	}
	return &dsu{p: p, r: make([]int, n)}
}

func (d *dsu) find(x int) int {
	for d.p[x] != x {
		d.p[x] = d.p[d.p[x]]
		x = d.p[x]
	}
	return x
}

func (d *dsu) union(a, b int) bool {
	ra, rb := d.find(a), d.find(b)
	if ra == rb {
		return false
	}
	if d.r[ra] < d.r[rb] {
		ra, rb = rb, ra
	}
	d.p[rb] = ra
	if d.r[ra] == d.r[rb] {
		d.r[ra]++
	}
	return true
}

func kruskalMST(n int, edges []wEdge) (int, []wEdge) {
	sorted := append([]wEdge(nil), edges...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].w < sorted[j].w })
	uf := newDSU(n)
	total := 0
	var mst []wEdge
	for _, e := range sorted {
		if uf.union(e.u, e.v) {
			total += e.w
			mst = append(mst, e)
		}
	}
	return total, mst
}

// --- Dijkstra ---

type pqItem struct {
	node int
	dist int
}

type minPQ []pqItem

func (p minPQ) Len() int           { return len(p) }
func (p minPQ) Less(i, j int) bool { return p[i].dist < p[j].dist }
func (p minPQ) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p *minPQ) Push(x any)        { *p = append(*p, x.(pqItem)) }
func (p *minPQ) Pop() any {
	old := *p
	v := old[len(old)-1]
	*p = old[:len(old)-1]
	return v
}

const infDist = math.MaxInt / 4

func dijkstra(n, src int, adj [][]wEdge) []int {
	dist := make([]int, n)
	for i := range dist {
		dist[i] = infDist
	}
	dist[src] = 0
	h := &minPQ{{node: src, dist: 0}}
	heap.Init(h)
	for h.Len() > 0 {
		cur := heap.Pop(h).(pqItem)
		if cur.dist > dist[cur.node] {
			continue
		}
		for _, e := range adj[cur.node] {
			nd := cur.dist + e.w
			if nd < dist[e.v] {
				dist[e.v] = nd
				heap.Push(h, pqItem{node: e.v, dist: nd})
			}
		}
	}
	return dist
}

// --- Bellman-Ford ---

func bellmanFord(n, src int, edges []wEdge) ([]int, bool) {
	dist := make([]int, n)
	for i := range dist {
		dist[i] = infDist
	}
	dist[src] = 0
	for i := 0; i < n-1; i++ {
		updated := false
		for _, e := range edges {
			if dist[e.u] < infDist && dist[e.u]+e.w < dist[e.v] {
				dist[e.v] = dist[e.u] + e.w
				updated = true
			}
		}
		if !updated {
			break
		}
	}
	for _, e := range edges {
		if dist[e.u] < infDist && dist[e.u]+e.w < dist[e.v] {
			return dist, true // negative cycle detected
		}
	}
	return dist, false
}

// --- Floyd-Warshall ---

func floydWarshall(n int, edges []wEdge) [][]int {
	dist := make([][]int, n)
	for i := range dist {
		dist[i] = make([]int, n)
		for j := range dist[i] {
			if i == j {
				dist[i][j] = 0
			} else {
				dist[i][j] = infDist
			}
		}
	}
	for _, e := range edges {
		if e.w < dist[e.u][e.v] {
			dist[e.u][e.v] = e.w
		}
	}
	for k := 0; k < n; k++ {
		for i := 0; i < n; i++ {
			if dist[i][k] == infDist {
				continue
			}
			for j := 0; j < n; j++ {
				if dist[k][j] < infDist && dist[i][k]+dist[k][j] < dist[i][j] {
					dist[i][j] = dist[i][k] + dist[k][j]
				}
			}
		}
	}
	return dist
}

func countComponents(n int, adj [][]int, skipV int, skipE edgePair) int {
	vis := make([]bool, n)
	if skipV >= 0 {
		vis[skipV] = true
	}
	comps := 0
	for i := 0; i < n; i++ {
		if vis[i] {
			continue
		}
		comps++
		q := []int{i}
		vis[i] = true
		for head := 0; head < len(q); head++ {
			u := q[head]
			for _, v := range adj[u] {
				if vis[v] {
					continue
				}
				a, b := u, v
				if a > b {
					a, b = b, a
				}
				if a == skipE.u && b == skipE.v {
					continue
				}
				vis[v] = true
				q = append(q, v)
			}
		}
	}
	return comps
}

func main() {
	// 1. Verify Tarjan SCC
	sccAdj := [][]int{
		{1}, {2}, {0, 3}, {4}, {5}, {3, 6}, {7}, {6},
	}
	sccs := tarjanSCC(8, sccAdj)
	if len(sccs) != 3 {
		panic(fmt.Sprintf("expected 3 SCCs, got %d", len(sccs)))
	}
	// Check sizes: {0,1,2}, {3,4,5}, {6,7}
	compOf := make([]int, 8)
	for cid, c := range sccs {
		for _, v := range c {
			compOf[v] = cid
		}
	}
	if compOf[0] != compOf[1] || compOf[1] != compOf[2] || compOf[3] != compOf[4] || compOf[4] != compOf[5] || compOf[6] != compOf[7] {
		panic("SCC membership mismatch")
	}

	// 2. Verify Bridges & Articulation Points against brute-force component counting
	uEdges := []edgePair{{0, 1}, {1, 2}, {2, 0}, {1, 3}, {3, 4}, {4, 5}, {5, 3}, {5, 6}}
	uAdj := make([][]int, 7)
	for _, e := range uEdges {
		uAdj[e.u] = append(uAdj[e.u], e.v)
		uAdj[e.v] = append(uAdj[e.v], e.u)
	}
	bridges, arts := bridgesAndArticulation(7, uAdj)
	baseComps := countComponents(7, uAdj, -1, edgePair{-1, -1})

	var expBridges []edgePair
	for _, e := range uEdges {
		if countComponents(7, uAdj, -1, e) > baseComps {
			expBridges = append(expBridges, e)
		}
	}
	sort.Slice(expBridges, func(i, j int) bool {
		if expBridges[i].u != expBridges[j].u {
			return expBridges[i].u < expBridges[j].u
		}
		return expBridges[i].v < expBridges[j].v
	})
	if len(bridges) != len(expBridges) {
		panic("bridge count mismatch")
	}
	for i := range bridges {
		if bridges[i] != expBridges[i] {
			panic("bridge mismatch")
		}
	}

	var expArts []int
	for v := 0; v < 7; v++ {
		if countComponents(7, uAdj, v, edgePair{-1, -1}) > baseComps {
			expArts = append(expArts, v)
		}
	}
	if len(arts) != len(expArts) {
		panic("articulation count mismatch")
	}
	for i := range arts {
		if arts[i] != expArts[i] {
			panic("articulation mismatch")
		}
	}

	// 3. Verify Kruskal MST
	mstEdges := []wEdge{
		{0, 1, 4}, {0, 2, 3}, {1, 2, 1}, {1, 3, 2},
		{2, 3, 4}, {3, 4, 2}, {4, 5, 6}, {2, 5, 5},
	}
	mstCost, mst := kruskalMST(6, mstEdges)
	// MST edges: (1,2,1), (1,3,2), (3,4,2), (0,2,3), (2,5,5) -> total = 13
	if len(mst) != 5 || mstCost != 13 {
		panic(fmt.Sprintf("MST mismatch: len=%d cost=%d", len(mst), mstCost))
	}

	// 4. Cross-verify Dijkstra, Bellman-Ford, and Floyd-Warshall on positive directed graph
	const N = 6
	dirEdges := []wEdge{
		{0, 1, 7}, {0, 2, 9}, {0, 5, 14},
		{1, 2, 10}, {1, 3, 15},
		{2, 3, 11}, {2, 5, 2},
		{3, 4, 6}, {4, 5, 9}, {5, 4, 3},
	}
	dirAdj := make([][]wEdge, N)
	for _, e := range dirEdges {
		dirAdj[e.u] = append(dirAdj[e.u], e)
	}
	fw := floydWarshall(N, dirEdges)
	for src := 0; src < N; src++ {
		dDist := dijkstra(N, src, dirAdj)
		bfDist, neg := bellmanFord(N, src, dirEdges)
		if neg {
			panic("unexpected negative cycle")
		}
		for dst := 0; dst < N; dst++ {
			if dDist[dst] != bfDist[dst] || dDist[dst] != fw[src][dst] {
				panic(fmt.Sprintf("shortest path mismatch %d->%d: dijk=%d bf=%d fw=%d", src, dst, dDist[dst], bfDist[dst], fw[src][dst]))
			}
		}
	}

	// 5. Verify Bellman-Ford negative cycle detection
	negEdges := []wEdge{{0, 1, 1}, {1, 2, -3}, {2, 0, 1}}
	if _, hasNeg := bellmanFord(3, 0, negEdges); !hasNeg {
		panic("failed to detect negative cycle")
	}

	fmt.Println("OK: projects/p092_graph_suite")
}
