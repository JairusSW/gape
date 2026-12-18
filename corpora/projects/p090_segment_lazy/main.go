package main

import (
	"fmt"
	"math"
	"math/rand"
)

// --- Segment Tree with Lazy Propagation (Range Add, Range Sum/Min/Max) ---

type segNode struct {
	sum  int64
	minV int64
	maxV int64
	lazy int64
}

type LazySegTree struct {
	n    int
	tree []segNode
}

func NewLazySegTree(arr []int64) *LazySegTree {
	n := len(arr)
	st := &LazySegTree{
		n:    n,
		tree: make([]segNode, 4*n),
	}
	st.build(1, 0, n-1, arr)
	return st
}

func (st *LazySegTree) build(node, l, r int, arr []int64) {
	if l == r {
		v := arr[l]
		st.tree[node] = segNode{sum: v, minV: v, maxV: v}
		return
	}
	mid := (l + r) / 2
	st.build(2*node, l, mid, arr)
	st.build(2*node+1, mid+1, r, arr)
	st.pull(node)
}

func (st *LazySegTree) apply(node, l, r int, delta int64) {
	st.tree[node].sum += delta * int64(r-l+1)
	st.tree[node].minV += delta
	st.tree[node].maxV += delta
	st.tree[node].lazy += delta
}

func (st *LazySegTree) push(node, l, r int) {
	if st.tree[node].lazy != 0 {
		mid := (l + r) / 2
		st.apply(2*node, l, mid, st.tree[node].lazy)
		st.apply(2*node+1, mid+1, r, st.tree[node].lazy)
		st.tree[node].lazy = 0
	}
}

func (st *LazySegTree) pull(node int) {
	lc, rc := st.tree[2*node], st.tree[2*node+1]
	st.tree[node].sum = lc.sum + rc.sum
	st.tree[node].minV = min(lc.minV, rc.minV)
	st.tree[node].maxV = max(lc.maxV, rc.maxV)
}

func (st *LazySegTree) RangeAdd(ql, qr int, delta int64) {
	st.rangeAdd(1, 0, st.n-1, ql, qr, delta)
}

func (st *LazySegTree) rangeAdd(node, l, r, ql, qr int, delta int64) {
	if ql <= l && r <= qr {
		st.apply(node, l, r, delta)
		return
	}
	st.push(node, l, r)
	mid := (l + r) / 2
	if ql <= mid {
		st.rangeAdd(2*node, l, mid, ql, qr, delta)
	}
	if qr > mid {
		st.rangeAdd(2*node+1, mid+1, r, ql, qr, delta)
	}
	st.pull(node)
}

func (st *LazySegTree) Query(ql, qr int) (sum, minV, maxV int64) {
	return st.query(1, 0, st.n-1, ql, qr)
}

func (st *LazySegTree) query(node, l, r, ql, qr int) (int64, int64, int64) {
	if ql <= l && r <= qr {
		return st.tree[node].sum, st.tree[node].minV, st.tree[node].maxV
	}
	st.push(node, l, r)
	mid := (l + r) / 2
	var s int64
	mn := int64(math.MaxInt64)
	mx := int64(math.MinInt64)
	if ql <= mid {
		ls, lmn, lmx := st.query(2*node, l, mid, ql, qr)
		s += ls
		mn = min(mn, lmn)
		mx = max(mx, lmx)
	}
	if qr > mid {
		rs, rmn, rmx := st.query(2*node+1, mid+1, r, ql, qr)
		s += rs
		mn = min(mn, rmn)
		mx = max(mx, rmx)
	}
	return s, mn, mx
}

// --- 2D Fenwick Tree (Binary Indexed Tree) ---

type Fenwick2D struct {
	rows, cols int
	bit        [][]int64
}

func NewFenwick2D(rows, cols int) *Fenwick2D {
	bit := make([][]int64, rows+1)
	for i := range bit {
		bit[i] = make([]int64, cols+1)
	}
	return &Fenwick2D{rows: rows, cols: cols, bit: bit}
}

func (f *Fenwick2D) Add(r, c int, delta int64) {
	for i := r + 1; i <= f.rows; i += i & -i {
		for j := c + 1; j <= f.cols; j += j & -j {
			f.bit[i][j] += delta
		}
	}
}

func (f *Fenwick2D) prefixSum(r, c int) int64 {
	var s int64
	for i := r + 1; i > 0; i -= i & -i {
		for j := c + 1; j > 0; j -= j & -j {
			s += f.bit[i][j]
		}
	}
	return s
}

func (f *Fenwick2D) RectSum(r1, c1, r2, c2 int) int64 {
	res := f.prefixSum(r2, c2)
	if r1 > 0 {
		res -= f.prefixSum(r1-1, c2)
	}
	if c1 > 0 {
		res -= f.prefixSum(r2, c1-1)
	}
	if r1 > 0 && c1 > 0 {
		res += f.prefixSum(r1-1, c1-1)
	}
	return res
}

func main() {
	rng := rand.New(rand.NewSource(90))

	// 1. Verify LazySegTree
	const N = 128
	ref := make([]int64, N)
	for i := range ref {
		ref[i] = int64(rng.Intn(201) - 100)
	}
	st := NewLazySegTree(ref)

	for step := 0; step < 500; step++ {
		l := rng.Intn(N)
		r := rng.Intn(N)
		if l > r {
			l, r = r, l
		}
		if rng.Intn(2) == 0 {
			delta := int64(rng.Intn(101) - 50)
			st.RangeAdd(l, r, delta)
			for i := l; i <= r; i++ {
				ref[i] += delta
			}
		} else {
			gs, gmn, gmx := st.Query(l, r)
			var ws int64
			wmn := ref[l]
			wmx := ref[l]
			for i := l; i <= r; i++ {
				ws += ref[i]
				if ref[i] < wmn {
					wmn = ref[i]
				}
				if ref[i] > wmx {
					wmx = ref[i]
				}
			}
			if gs != ws || gmn != wmn || gmx != wmx {
				panic(fmt.Sprintf("segtree mismatch [%d,%d]: got (%d,%d,%d) want (%d,%d,%d)", l, r, gs, gmn, gmx, ws, wmn, wmx))
			}
		}
	}

	// 2. Verify 2D Fenwick BIT
	const R, C = 24, 30
	grid := make([][]int64, R)
	for i := range grid {
		grid[i] = make([]int64, C)
	}
	bit := NewFenwick2D(R, C)

	for step := 0; step < 400; step++ {
		if rng.Intn(2) == 0 {
			r := rng.Intn(R)
			c := rng.Intn(C)
			delta := int64(rng.Intn(101) - 50)
			bit.Add(r, c, delta)
			grid[r][c] += delta
		} else {
			r1, r2 := rng.Intn(R), rng.Intn(R)
			c1, c2 := rng.Intn(C), rng.Intn(C)
			if r1 > r2 {
				r1, r2 = r2, r1
			}
			if c1 > c2 {
				c1, c2 = c2, c1
			}
			got := bit.RectSum(r1, c1, r2, c2)
			var want int64
			for i := r1; i <= r2; i++ {
				for j := c1; j <= c2; j++ {
					want += grid[i][j]
				}
			}
			if got != want {
				panic(fmt.Sprintf("Fenwick2D mismatch: got %d want %d", got, want))
			}
		}
	}

	fmt.Println("OK: projects/p090_segment_lazy")
}
