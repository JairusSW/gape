package main

import (
	"fmt"
	"sort"
)

type btItem struct {
	key int
	val string
}

type btNode struct {
	leaf     bool
	items    []btItem
	children []*btNode
}

type bTree struct {
	t    int // minimum degree (max keys = 2*t - 1, min keys = t - 1)
	root *btNode
	size int
}

func newBTree(t int) *bTree {
	if t < 2 {
		panic("min degree must be >= 2")
	}
	return &bTree{t: t, root: &btNode{leaf: true}}
}

func (tr *bTree) Get(key int) (string, bool) {
	return tr.getNode(tr.root, key)
}

func (tr *bTree) getNode(n *btNode, key int) (string, bool) {
	i := sort.Search(len(n.items), func(idx int) bool { return n.items[idx].key >= key })
	if i < len(n.items) && n.items[i].key == key {
		return n.items[i].val, true
	}
	if n.leaf {
		return "", false
	}
	return tr.getNode(n.children[i], key)
}

func (tr *bTree) Put(key int, val string) {
	if tr.updateIfExists(tr.root, key, val) {
		return
	}
	r := tr.root
	if len(r.items) == 2*tr.t-1 {
		s := &btNode{leaf: false, children: []*btNode{r}}
		tr.root = s
		tr.splitChild(s, 0)
		tr.insertNonFull(s, btItem{key: key, val: val})
	} else {
		tr.insertNonFull(r, btItem{key: key, val: val})
	}
	tr.size++
}

func (tr *bTree) updateIfExists(n *btNode, key int, val string) bool {
	i := sort.Search(len(n.items), func(idx int) bool { return n.items[idx].key >= key })
	if i < len(n.items) && n.items[i].key == key {
		n.items[i].val = val
		return true
	}
	if n.leaf {
		return false
	}
	return tr.updateIfExists(n.children[i], key, val)
}

func (tr *bTree) splitChild(parent *btNode, idx int) {
	t := tr.t
	y := parent.children[idx]
	z := &btNode{leaf: y.leaf}
	mid := y.items[t-1]
	z.items = append(z.items, y.items[t:]...)
	y.items = y.items[:t-1]
	if !y.leaf {
		z.children = append(z.children, y.children[t:]...)
		y.children = y.children[:t]
	}
	parent.children = append(parent.children, nil)
	copy(parent.children[idx+2:], parent.children[idx+1:])
	parent.children[idx+1] = z

	parent.items = append(parent.items, btItem{})
	copy(parent.items[idx+1:], parent.items[idx:])
	parent.items[idx] = mid
}

func (tr *bTree) insertNonFull(n *btNode, item btItem) {
	i := sort.Search(len(n.items), func(idx int) bool { return n.items[idx].key >= item.key })
	if n.leaf {
		n.items = append(n.items, btItem{})
		copy(n.items[i+1:], n.items[i:])
		n.items[i] = item
		return
	}
	if len(n.children[i].items) == 2*tr.t-1 {
		tr.splitChild(n, i)
		if item.key > n.items[i].key {
			i++
		}
	}
	tr.insertNonFull(n.children[i], item)
}

func (tr *bTree) Delete(key int) bool {
	if _, ok := tr.Get(key); !ok {
		return false
	}
	tr.deleteFromNode(tr.root, key)
	if len(tr.root.items) == 0 && !tr.root.leaf {
		tr.root = tr.root.children[0]
	}
	tr.size--
	return true
}

func (tr *bTree) deleteFromNode(n *btNode, key int) {
	t := tr.t
	idx := sort.Search(len(n.items), func(i int) bool { return n.items[i].key >= key })
	if idx < len(n.items) && n.items[idx].key == key {
		if n.leaf {
			n.items = append(n.items[:idx], n.items[idx+1:]...)
			return
		}
		if len(n.children[idx].items) >= t {
			pred := tr.getMax(n.children[idx])
			n.items[idx] = pred
			tr.deleteFromNode(n.children[idx], pred.key)
		} else if len(n.children[idx+1].items) >= t {
			succ := tr.getMin(n.children[idx+1])
			n.items[idx] = succ
			tr.deleteFromNode(n.children[idx+1], succ.key)
		} else {
			tr.mergeChildren(n, idx)
			tr.deleteFromNode(n.children[idx], key)
		}
		return
	}
	if n.leaf {
		return
	}
	if len(n.children[idx].items) < t {
		idx = tr.fillChild(n, idx)
	}
	tr.deleteFromNode(n.children[idx], key)
}

func (tr *bTree) getMax(n *btNode) btItem {
	for !n.leaf {
		n = n.children[len(n.children)-1]
	}
	return n.items[len(n.items)-1]
}

func (tr *bTree) getMin(n *btNode) btItem {
	for !n.leaf {
		n = n.children[0]
	}
	return n.items[0]
}

func (tr *bTree) fillChild(n *btNode, idx int) int {
	t := tr.t
	if idx > 0 && len(n.children[idx-1].items) >= t {
		child := n.children[idx]
		left := n.children[idx-1]
		child.items = append([]btItem{n.items[idx-1]}, child.items...)
		if !child.leaf {
			child.children = append([]*btNode{left.children[len(left.children)-1]}, child.children...)
			left.children = left.children[:len(left.children)-1]
		}
		n.items[idx-1] = left.items[len(left.items)-1]
		left.items = left.items[:len(left.items)-1]
		return idx
	}
	if idx < len(n.children)-1 && len(n.children[idx+1].items) >= t {
		child := n.children[idx]
		right := n.children[idx+1]
		child.items = append(child.items, n.items[idx])
		if !child.leaf {
			child.children = append(child.children, right.children[0])
			right.children = right.children[1:]
		}
		n.items[idx] = right.items[0]
		right.items = right.items[1:]
		return idx
	}
	if idx < len(n.children)-1 {
		tr.mergeChildren(n, idx)
		return idx
	}
	tr.mergeChildren(n, idx-1)
	return idx - 1
}

func (tr *bTree) mergeChildren(n *btNode, idx int) {
	left := n.children[idx]
	right := n.children[idx+1]
	left.items = append(left.items, n.items[idx])
	left.items = append(left.items, right.items...)
	if !left.leaf {
		left.children = append(left.children, right.children...)
	}
	n.items = append(n.items[:idx], n.items[idx+1:]...)
	n.children = append(n.children[:idx+1], n.children[idx+2:]...)
}

func (tr *bTree) RangeScan(lo, hi int) []btItem {
	var out []btItem
	var walk func(*btNode)
	walk = func(n *btNode) {
		for i, it := range n.items {
			if !n.leaf && it.key >= lo {
				walk(n.children[i])
			}
			if it.key >= lo && it.key <= hi {
				out = append(out, it)
			}
			if it.key > hi {
				return
			}
		}
		if !n.leaf {
			walk(n.children[len(n.items)])
		}
	}
	walk(tr.root)
	return out
}

func (tr *bTree) verify(n *btNode, isRoot bool, depth int, leafDepth *int) {
	if !isRoot && len(n.items) < tr.t-1 {
		panic("underflow node")
	}
	if len(n.items) > 2*tr.t-1 {
		panic("overflow node")
	}
	for i := 1; i < len(n.items); i++ {
		if n.items[i-1].key >= n.items[i].key {
			panic("keys not sorted")
		}
	}
	if n.leaf {
		if *leafDepth == -1 {
			*leafDepth = depth
		} else if *leafDepth != depth {
			panic("unbalanced leaves")
		}
		return
	}
	if len(n.children) != len(n.items)+1 {
		panic("child count mismatch")
	}
	for _, c := range n.children {
		tr.verify(c, false, depth+1, leafDepth)
	}
}

func main() {
	tr := newBTree(3)
	ref := make(map[int]string)

	// Insert in pseudo-random order using LCG.
	for i := 0; i < 200; i++ {
		k := (i*73 + 19) % 200
		v := fmt.Sprintf("val-%d", k)
		tr.Put(k, v)
		ref[k] = v
	}
	// Update some keys.
	for k := 0; k < 200; k += 7 {
		v := fmt.Sprintf("upd-%d", k)
		tr.Put(k, v)
		ref[k] = v
	}
	ld := -1
	tr.verify(tr.root, true, 0, &ld)

	// Delete half the keys.
	for i := 0; i < 100; i++ {
		k := (i*37 + 11) % 200
		if !tr.Delete(k) {
			panic(fmt.Sprintf("failed to delete %d", k))
		}
		delete(ref, k)
	}
	ld = -1
	tr.verify(tr.root, true, 0, &ld)

	if tr.size != len(ref) {
		panic(fmt.Sprintf("size mismatch %d != %d", tr.size, len(ref)))
	}
	for k := 0; k < 200; k++ {
		got, ok := tr.Get(k)
		want, wantOK := ref[k]
		if ok != wantOK || got != want {
			panic(fmt.Sprintf("get(%d) = (%q,%v), want (%q,%v)", k, got, ok, want, wantOK))
		}
	}
	scan := tr.RangeScan(40, 120)
	wantScan := 0
	for k := 40; k <= 120; k++ {
		if _, ok := ref[k]; ok {
			wantScan++
		}
	}
	if len(scan) != wantScan {
		panic(fmt.Sprintf("range scan %d != %d", len(scan), wantScan))
	}
	for i := 1; i < len(scan); i++ {
		if scan[i-1].key >= scan[i].key {
			panic("scan not ordered")
		}
	}
	fmt.Println("OK: projects/p029_btree_db")
}
