package main

import (
	"container/heap"
	"fmt"
	"math"
	"math/rand"
	"sort"
)

type Point2D struct {
	ID   int
	X, Y float64
}

func distSq(a, b Point2D) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return dx*dx + dy*dy
}

// --- 2D Quadtree ---

type Rect struct {
	MinX, MinY, MaxX, MaxY float64
}

func (r Rect) Contains(p Point2D) bool {
	return p.X >= r.MinX && p.X <= r.MaxX && p.Y >= r.MinY && p.Y <= r.MaxY
}

func (r Rect) IntersectsCircle(c Point2D, radSq float64) bool {
	cx := math.Max(r.MinX, math.Min(c.X, r.MaxX))
	cy := math.Max(r.MinY, math.Min(c.Y, r.MaxY))
	dx := c.X - cx
	dy := c.Y - cy
	return dx*dx+dy*dy <= radSq+1e-12
}

const quadCap = 4

type Quadtree struct {
	bounds   Rect
	points   []Point2D
	divided  bool
	children [4]*Quadtree
}

func NewQuadtree(bounds Rect) *Quadtree {
	return &Quadtree{bounds: bounds}
}

func (qt *Quadtree) subdivide() {
	mx := (qt.bounds.MinX + qt.bounds.MaxX) / 2
	my := (qt.bounds.MinY + qt.bounds.MaxY) / 2
	qt.children[0] = NewQuadtree(Rect{qt.bounds.MinX, qt.bounds.MinY, mx, my})
	qt.children[1] = NewQuadtree(Rect{mx, qt.bounds.MinY, qt.bounds.MaxX, my})
	qt.children[2] = NewQuadtree(Rect{qt.bounds.MinX, my, mx, qt.bounds.MaxY})
	qt.children[3] = NewQuadtree(Rect{mx, my, qt.bounds.MaxX, qt.bounds.MaxY})
	qt.divided = true
}

func (qt *Quadtree) Insert(p Point2D) bool {
	if !qt.bounds.Contains(p) {
		return false
	}
	if !qt.divided && len(qt.points) < quadCap {
		qt.points = append(qt.points, p)
		return true
	}
	if !qt.divided {
		qt.subdivide()
		old := qt.points
		qt.points = nil
		for _, op := range old {
			qt.insertChild(op)
		}
	}
	return qt.insertChild(p)
}

func (qt *Quadtree) insertChild(p Point2D) bool {
	for _, ch := range qt.children {
		if ch.Insert(p) {
			return true
		}
	}
	return false
}

func (qt *Quadtree) RadiusSearch(center Point2D, radius float64, out *[]int) {
	radSq := radius * radius
	if !qt.bounds.IntersectsCircle(center, radSq) {
		return
	}
	for _, p := range qt.points {
		if distSq(p, center) <= radSq+1e-12 {
			*out = append(*out, p.ID)
		}
	}
	if qt.divided {
		for _, ch := range qt.children {
			ch.RadiusSearch(center, radius, out)
		}
	}
}

// --- 2D K-D Tree ---

type kdNode struct {
	pt    Point2D
	axis  int
	left  *kdNode
	right *kdNode
}

func BuildKDTree(pts []Point2D) *kdNode {
	cp := append([]Point2D(nil), pts...)
	var build func(slice []Point2D, depth int) *kdNode
	build = func(slice []Point2D, depth int) *kdNode {
		if len(slice) == 0 {
			return nil
		}
		axis := depth % 2
		sort.Slice(slice, func(i, j int) bool {
			if axis == 0 {
				return slice[i].X < slice[j].X
			}
			return slice[i].Y < slice[j].Y
		})
		mid := len(slice) / 2
		return &kdNode{
			pt:    slice[mid],
			axis:  axis,
			left:  build(slice[:mid], depth+1),
			right: build(slice[mid+1:], depth+1),
		}
	}
	return build(cp, 0)
}

func (n *kdNode) RadiusSearch(center Point2D, radSq float64, out *[]int) {
	if n == nil {
		return
	}
	if distSq(n.pt, center) <= radSq+1e-12 {
		*out = append(*out, n.pt.ID)
	}
	var diff float64
	if n.axis == 0 {
		diff = center.X - n.pt.X
	} else {
		diff = center.Y - n.pt.Y
	}
	near, far := n.left, n.right
	if diff > 0 {
		near, far = n.right, n.left
	}
	near.RadiusSearch(center, radSq, out)
	if diff*diff <= radSq+1e-12 {
		far.RadiusSearch(center, radSq, out)
	}
}

type knnItem struct {
	id     int
	distSq float64
}

type maxKNNHeap []knnItem

func (h maxKNNHeap) Len() int           { return len(h) }
func (h maxKNNHeap) Less(i, j int) bool { return h[i].distSq > h[j].distSq }
func (h maxKNNHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *maxKNNHeap) Push(x any)        { *h = append(*h, x.(knnItem)) }
func (h *maxKNNHeap) Pop() any {
	old := *h
	v := old[len(old)-1]
	*h = old[:len(old)-1]
	return v
}

func (n *kdNode) KNN(target Point2D, k int) []knnItem {
	h := &maxKNNHeap{}
	heap.Init(h)
	var search func(cur *kdNode)
	search = func(cur *kdNode) {
		if cur == nil {
			return
		}
		d2 := distSq(cur.pt, target)
		if h.Len() < k {
			heap.Push(h, knnItem{id: cur.pt.ID, distSq: d2})
		} else if d2 < (*h)[0].distSq {
			(*h)[0] = knnItem{id: cur.pt.ID, distSq: d2}
			heap.Fix(h, 0)
		}
		var diff float64
		if cur.axis == 0 {
			diff = target.X - cur.pt.X
		} else {
			diff = target.Y - cur.pt.Y
		}
		near, far := cur.left, cur.right
		if diff > 0 {
			near, far = cur.right, cur.left
		}
		search(near)
		if h.Len() < k || diff*diff <= (*h)[0].distSq {
			search(far)
		}
	}
	search(n)
	res := make([]knnItem, h.Len())
	for i := len(res) - 1; i >= 0; i-- {
		res[i] = heap.Pop(h).(knnItem)
	}
	return res
}

func main() {
	rng := rand.New(rand.NewSource(94))
	const N = 300
	pts := make([]Point2D, N)
	qt := NewQuadtree(Rect{0, 0, 100, 100})
	for i := 0; i < N; i++ {
		pts[i] = Point2D{ID: i, X: rng.Float64() * 100, Y: rng.Float64() * 100}
		if !qt.Insert(pts[i]) {
			panic("quadtree insert failed")
		}
	}
	kd := BuildKDTree(pts)

	for q := 0; q < 50; q++ {
		target := Point2D{X: rng.Float64() * 100, Y: rng.Float64() * 100}
		radius := 5.0 + rng.Float64()*20.0
		radSq := radius * radius

		// Brute-force radius search
		var bfRad []int
		for _, p := range pts {
			if distSq(p, target) <= radSq+1e-12 {
				bfRad = append(bfRad, p.ID)
			}
		}
		sort.Ints(bfRad)

		var qtRad []int
		qt.RadiusSearch(target, radius, &qtRad)
		sort.Ints(qtRad)

		var kdRad []int
		kd.RadiusSearch(target, radSq, &kdRad)
		sort.Ints(kdRad)

		if len(qtRad) != len(bfRad) || len(kdRad) != len(bfRad) {
			panic(fmt.Sprintf("radius count mismatch: bf=%d qt=%d kd=%d", len(bfRad), len(qtRad), len(kdRad)))
		}
		for i := range bfRad {
			if qtRad[i] != bfRad[i] || kdRad[i] != bfRad[i] {
				panic("radius result mismatch")
			}
		}

		// Brute-force K-NN
		k := rng.Intn(10) + 1
		all := make([]knnItem, N)
		for i, p := range pts {
			all[i] = knnItem{id: p.ID, distSq: distSq(p, target)}
		}
		sort.Slice(all, func(i, j int) bool { return all[i].distSq < all[j].distSq })
		gotKNN := kd.KNN(target, k)
		if len(gotKNN) != k {
			panic("KNN len mismatch")
		}
		for i := 0; i < k; i++ {
			if math.Abs(gotKNN[i].distSq-all[i].distSq) > 1e-9 {
				panic("KNN distance mismatch")
			}
		}
	}

	fmt.Println("OK: projects/p094_quadtree_kdtree")
}
