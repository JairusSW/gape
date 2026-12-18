package main

import (
	"fmt"
	"math/rand"
	"sort"
)

type color bool

const (
	red   color = true
	black color = false
)

type rbNode struct {
	key    int
	val    int
	col    color
	left   *rbNode
	right  *rbNode
	parent *rbNode
}

type RBTree struct {
	root *rbNode
	nilN *rbNode
	size int
}

func NewRBTree() *RBTree {
	nilN := &rbNode{col: black}
	nilN.left = nilN
	nilN.right = nilN
	nilN.parent = nilN
	return &RBTree{root: nilN, nilN: nilN}
}

func (t *RBTree) Len() int { return t.size }

func (t *RBTree) rotateLeft(x *rbNode) {
	y := x.right
	x.right = y.left
	if y.left != t.nilN {
		y.left.parent = x
	}
	y.parent = x.parent
	if x.parent == t.nilN {
		t.root = y
	} else if x == x.parent.left {
		x.parent.left = y
	} else {
		x.parent.right = y
	}
	y.left = x
	x.parent = y
}

func (t *RBTree) rotateRight(y *rbNode) {
	x := y.left
	y.left = x.right
	if x.right != t.nilN {
		x.right.parent = y
	}
	x.parent = y.parent
	if y.parent == t.nilN {
		t.root = x
	} else if y == y.parent.right {
		y.parent.right = x
	} else {
		y.parent.left = x
	}
	x.right = y
	y.parent = x
}

func (t *RBTree) Get(key int) (int, bool) {
	n := t.search(key)
	if n == t.nilN {
		return 0, false
	}
	return n.val, true
}

func (t *RBTree) search(key int) *rbNode {
	curr := t.root
	for curr != t.nilN {
		if key < curr.key {
			curr = curr.left
		} else if key > curr.key {
			curr = curr.right
		} else {
			return curr
		}
	}
	return t.nilN
}

func (t *RBTree) Put(key, val int) {
	y := t.nilN
	x := t.root
	for x != t.nilN {
		y = x
		if key < x.key {
			x = x.left
		} else if key > x.key {
			x = x.right
		} else {
			x.val = val
			return
		}
	}
	z := &rbNode{
		key:    key,
		val:    val,
		col:    red,
		left:   t.nilN,
		right:  t.nilN,
		parent: y,
	}
	if y == t.nilN {
		t.root = z
	} else if z.key < y.key {
		y.left = z
	} else {
		y.right = z
	}
	t.size++
	t.insertFixup(z)
}

func (t *RBTree) insertFixup(z *rbNode) {
	for z.parent.col == red {
		if z.parent == z.parent.parent.left {
			y := z.parent.parent.right
			if y.col == red {
				z.parent.col = black
				y.col = black
				z.parent.parent.col = red
				z = z.parent.parent
			} else {
				if z == z.parent.right {
					z = z.parent
					t.rotateLeft(z)
				}
				z.parent.col = black
				z.parent.parent.col = red
				t.rotateRight(z.parent.parent)
			}
		} else {
			y := z.parent.parent.left
			if y.col == red {
				z.parent.col = black
				y.col = black
				z.parent.parent.col = red
				z = z.parent.parent
			} else {
				if z == z.parent.left {
					z = z.parent
					t.rotateRight(z)
				}
				z.parent.col = black
				z.parent.parent.col = red
				t.rotateLeft(z.parent.parent)
			}
		}
	}
	t.root.col = black
}

func (t *RBTree) transplant(u, v *rbNode) {
	if u.parent == t.nilN {
		t.root = v
	} else if u == u.parent.left {
		u.parent.left = v
	} else {
		u.parent.right = v
	}
	v.parent = u.parent
}

func (t *RBTree) minimum(x *rbNode) *rbNode {
	for x.left != t.nilN {
		x = x.left
	}
	return x
}

func (t *RBTree) Delete(key int) bool {
	z := t.search(key)
	if z == t.nilN {
		return false
	}
	y := z
	yOrigCol := y.col
	var x *rbNode
	if z.left == t.nilN {
		x = z.right
		t.transplant(z, z.right)
	} else if z.right == t.nilN {
		x = z.left
		t.transplant(z, z.left)
	} else {
		y = t.minimum(z.right)
		yOrigCol = y.col
		x = y.right
		if y.parent == z {
			x.parent = y
		} else {
			t.transplant(y, y.right)
			y.right = z.right
			y.right.parent = y
		}
		t.transplant(z, y)
		y.left = z.left
		y.left.parent = y
		y.col = z.col
	}
	t.size--
	if yOrigCol == black {
		t.deleteFixup(x)
	}
	t.nilN.parent = t.nilN
	return true
}

func (t *RBTree) deleteFixup(x *rbNode) {
	for x != t.root && x.col == black {
		if x == x.parent.left {
			w := x.parent.right
			if w.col == red {
				w.col = black
				x.parent.col = red
				t.rotateLeft(x.parent)
				w = x.parent.right
			}
			if w.left.col == black && w.right.col == black {
				w.col = red
				x = x.parent
			} else {
				if w.right.col == black {
					w.left.col = black
					w.col = red
					t.rotateRight(w)
					w = x.parent.right
				}
				w.col = x.parent.col
				x.parent.col = black
				w.right.col = black
				t.rotateLeft(x.parent)
				x = t.root
			}
		} else {
			w := x.parent.left
			if w.col == red {
				w.col = black
				x.parent.col = red
				t.rotateRight(x.parent)
				w = x.parent.left
			}
			if w.right.col == black && w.left.col == black {
				w.col = red
				x = x.parent
			} else {
				if w.left.col == black {
					w.right.col = black
					w.col = red
					t.rotateLeft(w)
					w = x.parent.left
				}
				w.col = x.parent.col
				x.parent.col = black
				w.left.col = black
				t.rotateRight(x.parent)
				x = t.root
			}
		}
	}
	x.col = black
}

func (t *RBTree) Verify() {
	if t.nilN.col != black {
		panic("sentinel must be black")
	}
	if t.root == t.nilN {
		if t.size != 0 {
			panic("non-zero size on empty tree")
		}
		return
	}
	if t.root.col != black {
		panic("root must be black")
	}
	if t.root.parent != t.nilN {
		panic("root parent must be nilN")
	}
	count := 0
	var prev int
	hasPrev := false
	var check func(n *rbNode) int
	check = func(n *rbNode) int {
		if n == t.nilN {
			return 1
		}
		if n.col == red {
			if n.left.col == red || n.right.col == red {
				panic("red-red violation")
			}
		}
		if n.left != t.nilN && n.left.parent != n {
			panic("left parent link broken")
		}
		if n.right != t.nilN && n.right.parent != n {
			panic("right parent link broken")
		}
		lbh := check(n.left)
		if hasPrev && n.key <= prev {
			panic("BST ordering violated")
		}
		prev = n.key
		hasPrev = true
		count++
		rbh := check(n.right)
		if lbh != rbh {
			panic(fmt.Sprintf("black-height mismatch: %d vs %d", lbh, rbh))
		}
		if n.col == black {
			return lbh + 1
		}
		return lbh
	}
	check(t.root)
	if count != t.size {
		panic(fmt.Sprintf("size mismatch: walked %d vs size %d", count, t.size))
	}
}

func main() {
	rng := rand.New(rand.NewSource(85))
	tree := NewRBTree()
	ref := make(map[int]int)

	for step := 0; step < 600; step++ {
		k := rng.Intn(180)
		if rng.Intn(3) < 2 {
			v := step*7 + k
			tree.Put(k, v)
			ref[k] = v
		} else {
			got := tree.Delete(k)
			_, existed := ref[k]
			if got != existed {
				panic("delete return mismatch")
			}
			delete(ref, k)
		}
		if step%10 == 0 {
			tree.Verify()
		}
	}
	tree.Verify()

	if tree.Len() != len(ref) {
		panic("final len mismatch")
	}
	keys := make([]int, 0, len(ref))
	for k, v := range ref {
		keys = append(keys, k)
		gv, ok := tree.Get(k)
		if !ok || gv != v {
			panic("get mismatch")
		}
	}

	// Delete all remaining keys in sorted order to exercise worst-case rebalancing
	sort.Ints(keys)
	for _, k := range keys {
		if !tree.Delete(k) {
			panic("expected delete to succeed")
		}
		tree.Verify()
	}
	if tree.Len() != 0 {
		panic("tree not empty after deleting all keys")
	}

	fmt.Println("OK: projects/p085_rbtree_map")
}
