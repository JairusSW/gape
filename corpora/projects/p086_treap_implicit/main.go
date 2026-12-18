package main

import (
	"fmt"
	"math/rand"
)

type treapNode struct {
	val   int64
	sum   int64
	size  int
	rev   bool
	prio  uint64
	left  *treapNode
	right *treapNode
}

func tSize(n *treapNode) int {
	if n == nil {
		return 0
	}
	return n.size
}

func tSum(n *treapNode) int64 {
	if n == nil {
		return 0
	}
	return n.sum
}

func push(n *treapNode) {
	if n == nil || !n.rev {
		return
	}
	n.left, n.right = n.right, n.left
	if n.left != nil {
		n.left.rev = !n.left.rev
	}
	if n.right != nil {
		n.right.rev = !n.right.rev
	}
	n.rev = false
}

func pull(n *treapNode) {
	if n == nil {
		return
	}
	n.size = 1 + tSize(n.left) + tSize(n.right)
	n.sum = n.val + tSum(n.left) + tSum(n.right)
}

func split(n *treapNode, k int) (*treapNode, *treapNode) {
	if n == nil {
		return nil, nil
	}
	push(n)
	lsize := tSize(n.left)
	if k <= lsize {
		l, r := split(n.left, k)
		n.left = r
		pull(n)
		return l, n
	}
	l, r := split(n.right, k-lsize-1)
	n.right = l
	pull(n)
	return n, r
}

func merge(a, b *treapNode) *treapNode {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	if a.prio > b.prio {
		push(a)
		a.right = merge(a.right, b)
		pull(a)
		return a
	}
	push(b)
	b.left = merge(a, b.left)
	pull(b)
	return b
}

type ImplicitTreap struct {
	root *treapNode
	rng  *rand.Rand
}

func NewImplicitTreap(seed int64) *ImplicitTreap {
	return &ImplicitTreap{rng: rand.New(rand.NewSource(seed))}
}

func (tr *ImplicitTreap) Len() int {
	return tSize(tr.root)
}

func (tr *ImplicitTreap) Insert(pos int, val int64) {
	l, r := split(tr.root, pos)
	node := &treapNode{val: val, sum: val, size: 1, prio: tr.rng.Uint64()}
	tr.root = merge(merge(l, node), r)
}

func (tr *ImplicitTreap) Delete(pos int) {
	l, rest := split(tr.root, pos)
	_, r := split(rest, 1)
	tr.root = merge(l, r)
}

func (tr *ImplicitTreap) Reverse(lo, hi int) {
	if lo >= hi {
		return
	}
	l, rest := split(tr.root, lo)
	mid, r := split(rest, hi-lo+1)
	if mid != nil {
		mid.rev = !mid.rev
	}
	tr.root = merge(merge(l, mid), r)
}

func (tr *ImplicitTreap) RangeSum(lo, hi int) int64 {
	l, rest := split(tr.root, lo)
	mid, r := split(rest, hi-lo+1)
	ans := tSum(mid)
	tr.root = merge(merge(l, mid), r)
	return ans
}

func (tr *ImplicitTreap) RotateRight(k int) {
	n := tr.Len()
	if n == 0 {
		return
	}
	k %= n
	if k == 0 {
		return
	}
	l, r := split(tr.root, n-k)
	tr.root = merge(r, l)
}

func (tr *ImplicitTreap) ToSlice() []int64 {
	out := make([]int64, 0, tr.Len())
	var walk func(n *treapNode)
	walk = func(n *treapNode) {
		if n == nil {
			return
		}
		push(n)
		walk(n.left)
		out = append(out, n.val)
		walk(n.right)
	}
	walk(tr.root)
	return out
}

func main() {
	rng := rand.New(rand.NewSource(86))
	tr := NewImplicitTreap(8601)
	var ref []int64

	for step := 0; step < 500; step++ {
		op := rng.Intn(5)
		switch op {
		case 0: // insert
			pos := rng.Intn(len(ref) + 1)
			val := int64(rng.Intn(2001) - 1000)
			tr.Insert(pos, val)
			ref = append(ref, 0)
			copy(ref[pos+1:], ref[pos:])
			ref[pos] = val
		case 1: // delete
			if len(ref) > 0 {
				pos := rng.Intn(len(ref))
				tr.Delete(pos)
				ref = append(ref[:pos], ref[pos+1:]...)
			}
		case 2: // reverse range
			if len(ref) > 0 {
				a := rng.Intn(len(ref))
				b := rng.Intn(len(ref))
				if a > b {
					a, b = b, a
				}
				tr.Reverse(a, b)
				for i, j := a, b; i < j; i, j = i+1, j-1 {
					ref[i], ref[j] = ref[j], ref[i]
				}
			}
		case 3: // range sum
			if len(ref) > 0 {
				a := rng.Intn(len(ref))
				b := rng.Intn(len(ref))
				if a > b {
					a, b = b, a
				}
				got := tr.RangeSum(a, b)
				var want int64
				for i := a; i <= b; i++ {
					want += ref[i]
				}
				if got != want {
					panic(fmt.Sprintf("range sum [%d,%d]: got %d want %d", a, b, got, want))
				}
			}
		case 4: // rotate right
			if len(ref) > 0 {
				k := rng.Intn(len(ref))
				tr.RotateRight(k)
				if k > 0 {
					tail := append([]int64{}, ref[len(ref)-k:]...)
					ref = append(tail, ref[:len(ref)-k]...)
				}
			}
		}

		if tr.Len() != len(ref) {
			panic("len mismatch")
		}
		if step%25 == 0 {
			got := tr.ToSlice()
			if len(got) != len(ref) {
				panic("slice len mismatch")
			}
			for i := range ref {
				if got[i] != ref[i] {
					panic("slice element mismatch")
				}
			}
		}
	}

	got := tr.ToSlice()
	for i := range ref {
		if got[i] != ref[i] {
			panic("final slice mismatch")
		}
	}

	fmt.Println("OK: projects/p086_treap_implicit")
}
