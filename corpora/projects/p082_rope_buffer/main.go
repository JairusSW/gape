package main

import (
	"fmt"
	"math/rand"
	"strings"
)

const maxLeafLen = 32

type ropeNode struct {
	left, right *ropeNode
	weight      int
	total       int
	height      int
	text        string
}

func newLeaf(s string) *ropeNode {
	return &ropeNode{
		weight: len(s),
		total:  len(s),
		height: 1,
		text:   s,
	}
}

func (n *ropeNode) isLeaf() bool {
	return n.left == nil && n.right == nil
}

func nodeHeight(n *ropeNode) int {
	if n == nil {
		return 0
	}
	return n.height
}

func nodeTotal(n *ropeNode) int {
	if n == nil {
		return 0
	}
	return n.total
}

func (n *ropeNode) update() {
	if n.isLeaf() {
		n.weight = len(n.text)
		n.total = len(n.text)
		n.height = 1
		return
	}
	n.weight = nodeTotal(n.left)
	n.total = n.weight + nodeTotal(n.right)
	lh, rh := nodeHeight(n.left), nodeHeight(n.right)
	if lh > rh {
		n.height = lh + 1
	} else {
		n.height = rh + 1
	}
}

func rotateRight(y *ropeNode) *ropeNode {
	x := y.left
	y.left = x.right
	x.right = y
	y.update()
	x.update()
	return x
}

func rotateLeft(x *ropeNode) *ropeNode {
	y := x.right
	x.right = y.left
	y.left = x
	x.update()
	y.update()
	return y
}

func balance(n *ropeNode) *ropeNode {
	n.update()
	bf := nodeHeight(n.left) - nodeHeight(n.right)
	if bf > 1 {
		if nodeHeight(n.left.left) < nodeHeight(n.left.right) {
			n.left = rotateLeft(n.left)
		}
		return rotateRight(n)
	}
	if bf < -1 {
		if nodeHeight(n.right.right) < nodeHeight(n.right.left) {
			n.right = rotateRight(n.right)
		}
		return rotateLeft(n)
	}
	return n
}

func joinBalanced(a, b *ropeNode) *ropeNode {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	if a.isLeaf() && b.isLeaf() && len(a.text)+len(b.text) <= maxLeafLen {
		return newLeaf(a.text + b.text)
	}
	if nodeHeight(a) > nodeHeight(b)+1 {
		a.right = joinBalanced(a.right, b)
		return balance(a)
	}
	if nodeHeight(b) > nodeHeight(a)+1 {
		b.left = joinBalanced(a, b.left)
		return balance(b)
	}
	n := &ropeNode{left: a, right: b}
	n.update()
	return n
}

func buildFromString(s string) *ropeNode {
	if len(s) == 0 {
		return nil
	}
	if len(s) <= maxLeafLen {
		return newLeaf(s)
	}
	mid := len(s) / 2
	return joinBalanced(buildFromString(s[:mid]), buildFromString(s[mid:]))
}

func splitNode(n *ropeNode, idx int) (*ropeNode, *ropeNode) {
	if n == nil {
		return nil, nil
	}
	if idx <= 0 {
		return nil, n
	}
	if idx >= n.total {
		return n, nil
	}
	if n.isLeaf() {
		return newLeaf(n.text[:idx]), newLeaf(n.text[idx:])
	}
	if idx < n.weight {
		ll, lr := splitNode(n.left, idx)
		return ll, joinBalanced(lr, n.right)
	}
	if idx > n.weight {
		rl, rr := splitNode(n.right, idx-n.weight)
		return joinBalanced(n.left, rl), rr
	}
	return n.left, n.right
}

type Rope struct {
	root *ropeNode
}

func NewRope(s string) *Rope {
	return &Rope{root: buildFromString(s)}
}

func (r *Rope) Len() int {
	return nodeTotal(r.root)
}

func (r *Rope) Concat(other *Rope) *Rope {
	return &Rope{root: joinBalanced(r.root, other.root)}
}

func (r *Rope) Split(idx int) (*Rope, *Rope) {
	l, ri := splitNode(r.root, idx)
	return &Rope{root: l}, &Rope{root: ri}
}

func (r *Rope) Insert(pos int, s string) {
	if len(s) == 0 {
		return
	}
	l, ri := splitNode(r.root, pos)
	mid := buildFromString(s)
	r.root = joinBalanced(joinBalanced(l, mid), ri)
}

func (r *Rope) Delete(pos, length int) {
	if length <= 0 {
		return
	}
	l, rest := splitNode(r.root, pos)
	_, ri := splitNode(rest, length)
	r.root = joinBalanced(l, ri)
}

func (r *Rope) ByteAt(idx int) byte {
	n := r.root
	for n != nil {
		if n.isLeaf() {
			return n.text[idx]
		}
		if idx < n.weight {
			n = n.left
		} else {
			idx -= n.weight
			n = n.right
		}
	}
	panic("index out of range")
}

func (r *Rope) Substr(start, end int) string {
	if start >= end {
		return ""
	}
	var sb strings.Builder
	sb.Grow(end - start)
	var collect func(n *ropeNode, lo, hi int)
	collect = func(n *ropeNode, lo, hi int) {
		if n == nil || lo >= hi {
			return
		}
		if n.isLeaf() {
			sb.WriteString(n.text[lo:hi])
			return
		}
		if lo < n.weight {
			rhi := hi
			if rhi > n.weight {
				rhi = n.weight
			}
			collect(n.left, lo, rhi)
		}
		if hi > n.weight {
			llo := lo - n.weight
			if llo < 0 {
				llo = 0
			}
			collect(n.right, llo, hi-n.weight)
		}
	}
	collect(r.root, start, end)
	return sb.String()
}

func (r *Rope) String() string {
	var sb strings.Builder
	sb.Grow(r.Len())
	var walk func(n *ropeNode)
	walk = func(n *ropeNode) {
		if n == nil {
			return
		}
		if n.isLeaf() {
			sb.WriteString(n.text)
			return
		}
		walk(n.left)
		walk(n.right)
	}
	walk(r.root)
	return sb.String()
}

func verifyNode(n *ropeNode) (int, int) {
	if n == nil {
		return 0, 0
	}
	if n.isLeaf() {
		if n.weight != len(n.text) || n.total != len(n.text) || n.height != 1 {
			panic("corrupt leaf metadata")
		}
		return n.total, 1
	}
	lt, lh := verifyNode(n.left)
	rt, rh := verifyNode(n.right)
	diff := lh - rh
	if diff < -1 || diff > 1 {
		panic(fmt.Sprintf("AVL balance violated: lh=%d rh=%d", lh, rh))
	}
	expH := lh + 1
	if rh > lh {
		expH = rh + 1
	}
	if n.weight != lt || n.total != lt+rt || n.height != expH {
		panic("corrupt internal metadata")
	}
	return n.total, expH
}

func main() {
	rng := rand.New(rand.NewSource(82))
	ref := "The quick brown fox jumps over the lazy dog. "
	rope := NewRope(ref)

	alphabet := "abcdefghijklmnopqrstuvwxyz0123456789 \n"
	for step := 0; step < 300; step++ {
		op := rng.Intn(4)
		switch op {
		case 0: // insert
			pos := rng.Intn(len(ref) + 1)
			n := rng.Intn(40) + 1
			buf := make([]byte, n)
			for i := range buf {
				buf[i] = alphabet[rng.Intn(len(alphabet))]
			}
			s := string(buf)
			rope.Insert(pos, s)
			ref = ref[:pos] + s + ref[pos:]
		case 1: // delete
			if len(ref) > 0 {
				pos := rng.Intn(len(ref))
				maxDel := len(ref) - pos
				if maxDel > 35 {
					maxDel = 35
				}
				l := rng.Intn(maxDel) + 1
				rope.Delete(pos, l)
				ref = ref[:pos] + ref[pos+l:]
			}
		case 2: // split + concat swap
			if len(ref) > 1 {
				pos := rng.Intn(len(ref)-1) + 1
				left, right := rope.Split(pos)
				rope = right.Concat(left)
				ref = ref[pos:] + ref[:pos]
			}
		case 3: // substr + byteAt check
			if len(ref) > 0 {
				a := rng.Intn(len(ref))
				b := a + rng.Intn(len(ref)-a) + 1
				if got := rope.Substr(a, b); got != ref[a:b] {
					panic("substr mismatch")
				}
				if got := rope.ByteAt(a); got != ref[a] {
					panic("byteAt mismatch")
				}
			}
		}

		if rope.Len() != len(ref) {
			panic("length mismatch")
		}
		if step%10 == 0 {
			verifyNode(rope.root)
			if rope.String() != ref {
				panic("string mismatch")
			}
		}
	}

	verifyNode(rope.root)
	if rope.String() != ref {
		panic("final string mismatch")
	}

	fmt.Println("OK: projects/p082_rope_buffer")
}
