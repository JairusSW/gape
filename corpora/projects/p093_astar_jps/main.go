package main

import (
	"container/heap"
	"fmt"
	"math"
	"math/rand"
)

type pt struct{ x, y int }

type Grid struct {
	w, h    int
	blocked []bool
}

func NewGrid(w, h int) *Grid {
	return &Grid{w: w, h: h, blocked: make([]bool, w*h)}
}

func (g *Grid) SetBlocked(x, y int, b bool) {
	g.blocked[y*g.w+x] = b
}

func (g *Grid) Passable(x, y int) bool {
	if x < 0 || y < 0 || x >= g.w || y >= g.h {
		return false
	}
	return !g.blocked[y*g.w+x]
}

func octile(a, b pt) float64 {
	dx := math.Abs(float64(a.x - b.x))
	dy := math.Abs(float64(a.y - b.y))
	if dx > dy {
		return dx + (math.Sqrt2-1)*dy
	}
	return dy + (math.Sqrt2-1)*dx
}

type pqNode struct {
	p pt
	f float64
	g float64
}

type nodeHeap []pqNode

func (h nodeHeap) Len() int           { return len(h) }
func (h nodeHeap) Less(i, j int) bool { return h[i].f < h[j].f }
func (h nodeHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *nodeHeap) Push(x any)        { *h = append(*h, x.(pqNode)) }
func (h *nodeHeap) Pop() any {
	old := *h
	v := old[len(old)-1]
	*h = old[:len(old)-1]
	return v
}

var dirs8 = [8]pt{
	{1, 0}, {-1, 0}, {0, 1}, {0, -1},
	{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
}

func (g *Grid) AStar(start, goal pt, useHeuristic bool) ([]pt, float64, bool) {
	if !g.Passable(start.x, start.y) || !g.Passable(goal.x, goal.y) {
		return nil, 0, false
	}
	n := g.w * g.h
	gScore := make([]float64, n)
	parent := make([]int, n)
	for i := range gScore {
		gScore[i] = math.Inf(1)
		parent[i] = -1
	}
	idx := func(p pt) int { return p.y*g.w + p.x }

	gScore[idx(start)] = 0
	h0 := 0.0
	if useHeuristic {
		h0 = octile(start, goal)
	}
	open := &nodeHeap{{p: start, f: h0, g: 0}}
	heap.Init(open)

	for open.Len() > 0 {
		cur := heap.Pop(open).(pqNode)
		ci := idx(cur.p)
		if cur.g > gScore[ci]+1e-12 {
			continue
		}
		if cur.p == goal {
			return reconstructPath(parent, g.w, start, goal), cur.g, true
		}
		for _, d := range dirs8 {
			nx, ny := cur.p.x+d.x, cur.p.y+d.y
			if !g.Passable(nx, ny) {
				continue
			}
			step := 1.0
			if d.x != 0 && d.y != 0 {
				step = math.Sqrt2
			}
			ng := cur.g + step
			ni := ny*g.w + nx
			if ng+1e-12 < gScore[ni] {
				gScore[ni] = ng
				parent[ni] = ci
				h := 0.0
				if useHeuristic {
					h = octile(pt{nx, ny}, goal)
				}
				heap.Push(open, pqNode{p: pt{nx, ny}, f: ng + h, g: ng})
			}
		}
	}
	return nil, 0, false
}

func reconstructPath(parent []int, w int, start, goal pt) []pt {
	var rev []pt
	cur := goal.y*w + goal.x
	startIdx := start.y*w + start.x
	for cur != -1 {
		rev = append(rev, pt{cur % w, cur / w})
		if cur == startIdx {
			break
		}
		cur = parent[cur]
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

// --- Jump Point Search (Harabor & Grastien 2011) ---

func (g *Grid) jump(x, y, dx, dy int, goal pt) (pt, bool) {
	nx, ny := x+dx, y+dy
	if !g.Passable(nx, ny) {
		return pt{}, false
	}
	if nx == goal.x && ny == goal.y {
		return pt{nx, ny}, true
	}
	if dx != 0 && dy != 0 {
		// Diagonal forced neighbors
		if (g.Passable(nx-dx, ny+dy) && !g.Passable(nx-dx, ny)) ||
			(g.Passable(nx+dx, ny-dy) && !g.Passable(nx, ny-dy)) {
			return pt{nx, ny}, true
		}
		// Horizontal and vertical sub-jumps
		if _, ok := g.jump(nx, ny, dx, 0, goal); ok {
			return pt{nx, ny}, true
		}
		if _, ok := g.jump(nx, ny, 0, dy, goal); ok {
			return pt{nx, ny}, true
		}
	} else if dx != 0 {
		if (g.Passable(nx+dx, ny+1) && !g.Passable(nx, ny+1)) ||
			(g.Passable(nx+dx, ny-1) && !g.Passable(nx, ny-1)) {
			return pt{nx, ny}, true
		}
	} else {
		if (g.Passable(nx+1, ny+dy) && !g.Passable(nx+1, ny)) ||
			(g.Passable(nx-1, ny+dy) && !g.Passable(nx-1, ny)) {
			return pt{nx, ny}, true
		}
	}
	return g.jump(nx, ny, dx, dy, goal)
}

func (g *Grid) prunedDirs(cur pt, hasParent bool, par pt) []pt {
	if !hasParent {
		return dirs8[:]
	}
	dx := cur.x - par.x
	if dx > 0 {
		dx = 1
	} else if dx < 0 {
		dx = -1
	}
	dy := cur.y - par.y
	if dy > 0 {
		dy = 1
	} else if dy < 0 {
		dy = -1
	}
	var dirs []pt
	if dx != 0 && dy != 0 {
		dirs = append(dirs, pt{dx, 0}, pt{0, dy}, pt{dx, dy})
		if !g.Passable(cur.x-dx, cur.y) {
			dirs = append(dirs, pt{-dx, dy})
		}
		if !g.Passable(cur.x, cur.y-dy) {
			dirs = append(dirs, pt{dx, -dy})
		}
	} else if dx != 0 {
		dirs = append(dirs, pt{dx, 0})
		if !g.Passable(cur.x, cur.y+1) {
			dirs = append(dirs, pt{dx, 1})
		}
		if !g.Passable(cur.x, cur.y-1) {
			dirs = append(dirs, pt{dx, -1})
		}
	} else {
		dirs = append(dirs, pt{0, dy})
		if !g.Passable(cur.x+1, cur.y) {
			dirs = append(dirs, pt{1, dy})
		}
		if !g.Passable(cur.x-1, cur.y) {
			dirs = append(dirs, pt{-1, dy})
		}
	}
	return dirs
}

func (g *Grid) JPS(start, goal pt) ([]pt, float64, bool) {
	if !g.Passable(start.x, start.y) || !g.Passable(goal.x, goal.y) {
		return nil, 0, false
	}
	n := g.w * g.h
	gScore := make([]float64, n)
	parent := make([]int, n)
	for i := range gScore {
		gScore[i] = math.Inf(1)
		parent[i] = -1
	}
	idx := func(p pt) int { return p.y*g.w + p.x }

	gScore[idx(start)] = 0
	open := &nodeHeap{{p: start, f: octile(start, goal), g: 0}}
	heap.Init(open)

	for open.Len() > 0 {
		cur := heap.Pop(open).(pqNode)
		ci := idx(cur.p)
		if cur.g > gScore[ci]+1e-12 {
			continue
		}
		if cur.p == goal {
			return reconstructPath(parent, g.w, start, goal), cur.g, true
		}
		hasPar := parent[ci] != -1
		var par pt
		if hasPar {
			par = pt{parent[ci] % g.w, parent[ci] / g.w}
		}
		for _, d := range g.prunedDirs(cur.p, hasPar, par) {
			jp, ok := g.jump(cur.p.x, cur.p.y, d.x, d.y, goal)
			if !ok {
				continue
			}
			ng := cur.g + octile(cur.p, jp)
			ji := idx(jp)
			if ng+1e-12 < gScore[ji] {
				gScore[ji] = ng
				parent[ji] = ci
				heap.Push(open, pqNode{p: jp, f: ng + octile(jp, goal), g: ng})
			}
		}
	}
	return nil, 0, false
}

func verifyPathWalkable(g *Grid, waypoints []pt, start, goal pt) {
	if len(waypoints) == 0 || waypoints[0] != start || waypoints[len(waypoints)-1] != goal {
		panic("invalid path endpoints")
	}
	for i := 0; i+1 < len(waypoints); i++ {
		a, b := waypoints[i], waypoints[i+1]
		dx := b.x - a.x
		dy := b.y - a.y
		sx, sy := 0, 0
		if dx > 0 {
			sx = 1
		} else if dx < 0 {
			sx = -1
		}
		if dy > 0 {
			sy = 1
		} else if dy < 0 {
			sy = -1
		}
		x, y := a.x, a.y
		for x != b.x || y != b.y {
			x += sx
			y += sy
			if !g.Passable(x, y) {
				panic("path passes through obstacle")
			}
		}
	}
}

func main() {
	rng := rand.New(rand.NewSource(93))
	foundCount := 0

	for trial := 0; trial < 20; trial++ {
		g := NewGrid(28, 28)
		for y := 0; y < 28; y++ {
			for x := 0; x < 28; x++ {
				if rng.Float64() < 0.25 {
					g.SetBlocked(x, y, true)
				}
			}
		}
		start := pt{0, 0}
		goal := pt{27, 27}
		g.SetBlocked(start.x, start.y, false)
		g.SetBlocked(goal.x, goal.y, false)

		pDijk, cDijk, okDijk := g.AStar(start, goal, false)
		pAStar, cAStar, okAStar := g.AStar(start, goal, true)
		pJPS, cJPS, okJPS := g.JPS(start, goal)

		if okDijk != okAStar || okDijk != okJPS {
			panic("reachability mismatch between Dijkstra, A*, and JPS")
		}
		if okDijk {
			foundCount++
			if math.Abs(cDijk-cAStar) > 1e-6 || math.Abs(cDijk-cJPS) > 1e-6 {
				panic(fmt.Sprintf("path cost mismatch: dijk=%.6f astar=%.6f jps=%.6f", cDijk, cAStar, cJPS))
			}
			verifyPathWalkable(g, pDijk, start, goal)
			verifyPathWalkable(g, pAStar, start, goal)
			verifyPathWalkable(g, pJPS, start, goal)
		}
	}

	if foundCount < 10 {
		panic("too few solvable grids tested")
	}

	fmt.Println("OK: projects/p093_astar_jps")
}
