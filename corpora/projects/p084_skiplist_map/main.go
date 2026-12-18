package main

import (
	"cmp"
	"fmt"
	"math/rand"
	"sort"
)

const maxSkipLevel = 16

type skipNode[K cmp.Ordered, V any] struct {
	key     K
	val     V
	forward []*skipNode[K, V]
	span    []int
}

type SkipList[K cmp.Ordered, V any] struct {
	head   *skipNode[K, V]
	level  int
	length int
	rng    *rand.Rand
}

func NewSkipList[K cmp.Ordered, V any](seed int64) *SkipList[K, V] {
	head := &skipNode[K, V]{
		forward: make([]*skipNode[K, V], maxSkipLevel),
		span:    make([]int, maxSkipLevel),
	}
	return &SkipList[K, V]{
		head:  head,
		level: 1,
		rng:   rand.New(rand.NewSource(seed)),
	}
}

func (sl *SkipList[K, V]) randomLevel() int {
	lvl := 1
	for lvl < maxSkipLevel && sl.rng.Intn(4) == 0 {
		lvl++
	}
	return lvl
}

func (sl *SkipList[K, V]) Len() int {
	return sl.length
}

func (sl *SkipList[K, V]) Get(key K) (V, bool) {
	curr := sl.head
	for i := sl.level - 1; i >= 0; i-- {
		for curr.forward[i] != nil && curr.forward[i].key < key {
			curr = curr.forward[i]
		}
	}
	curr = curr.forward[0]
	if curr != nil && curr.key == key {
		return curr.val, true
	}
	var zero V
	return zero, false
}

func (sl *SkipList[K, V]) Set(key K, val V) {
	var update [maxSkipLevel]*skipNode[K, V]
	var rank [maxSkipLevel]int

	curr := sl.head
	for i := sl.level - 1; i >= 0; i-- {
		if i < sl.level-1 {
			rank[i] = rank[i+1]
		}
		for curr.forward[i] != nil && curr.forward[i].key < key {
			rank[i] += curr.span[i]
			curr = curr.forward[i]
		}
		update[i] = curr
	}

	if existing := update[0].forward[0]; existing != nil && existing.key == key {
		existing.val = val
		return
	}

	lvl := sl.randomLevel()
	if lvl > sl.level {
		for i := sl.level; i < lvl; i++ {
			rank[i] = 0
			update[i] = sl.head
			update[i].span[i] = sl.length
		}
		sl.level = lvl
	}

	node := &skipNode[K, V]{
		key:     key,
		val:     val,
		forward: make([]*skipNode[K, V], lvl),
		span:    make([]int, lvl),
	}
	for i := 0; i < lvl; i++ {
		node.forward[i] = update[i].forward[i]
		update[i].forward[i] = node
		node.span[i] = update[i].span[i] - (rank[0] - rank[i])
		update[i].span[i] = (rank[0] - rank[i]) + 1
	}
	for i := lvl; i < sl.level; i++ {
		update[i].span[i]++
	}
	sl.length++
}

func (sl *SkipList[K, V]) Delete(key K) bool {
	var update [maxSkipLevel]*skipNode[K, V]
	curr := sl.head
	for i := sl.level - 1; i >= 0; i-- {
		for curr.forward[i] != nil && curr.forward[i].key < key {
			curr = curr.forward[i]
		}
		update[i] = curr
	}

	target := update[0].forward[0]
	if target == nil || target.key != key {
		return false
	}

	for i := 0; i < sl.level; i++ {
		if update[i].forward[i] == target {
			update[i].span[i] += target.span[i] - 1
			update[i].forward[i] = target.forward[i]
		} else {
			update[i].span[i]--
		}
	}
	for sl.level > 1 && sl.head.forward[sl.level-1] == nil {
		sl.head.span[sl.level-1] = 0
		sl.level--
	}
	sl.length--
	return true
}

// Rank returns the 0-based rank of key if present.
func (sl *SkipList[K, V]) Rank(key K) (int, bool) {
	r := 0
	curr := sl.head
	for i := sl.level - 1; i >= 0; i-- {
		for curr.forward[i] != nil && curr.forward[i].key < key {
			r += curr.span[i]
			curr = curr.forward[i]
		}
	}
	if curr.forward[0] != nil && curr.forward[0].key == key {
		return r, true
	}
	return -1, false
}

// Select returns the key and value at 0-based rank k.
func (sl *SkipList[K, V]) Select(k int) (K, V, bool) {
	if k < 0 || k >= sl.length {
		var zk K
		var zv V
		return zk, zv, false
	}
	target := k + 1
	trav := 0
	curr := sl.head
	for i := sl.level - 1; i >= 0; i-- {
		for curr.forward[i] != nil && trav+curr.span[i] <= target {
			trav += curr.span[i]
			curr = curr.forward[i]
		}
	}
	return curr.key, curr.val, true
}

// Range iterates over all entries with lo <= key <= hi in ascending order.
func (sl *SkipList[K, V]) Range(lo, hi K, fn func(K, V) bool) {
	curr := sl.head
	for i := sl.level - 1; i >= 0; i-- {
		for curr.forward[i] != nil && curr.forward[i].key < lo {
			curr = curr.forward[i]
		}
	}
	curr = curr.forward[0]
	for curr != nil && curr.key <= hi {
		if !fn(curr.key, curr.val) {
			return
		}
		curr = curr.forward[0]
	}
}

func main() {
	sl := NewSkipList[int, int](84)
	ref := make(map[int]int)
	rng := rand.New(rand.NewSource(8400))

	for step := 0; step < 600; step++ {
		op := rng.Intn(3)
		k := rng.Intn(200)
		switch op {
		case 0, 1:
			v := step*10 + k
			sl.Set(k, v)
			ref[k] = v
		case 2:
			got := sl.Delete(k)
			_, existed := ref[k]
			if got != existed {
				panic("delete mismatch")
			}
			delete(ref, k)
		}

		if sl.Len() != len(ref) {
			panic("length mismatch")
		}

		if step%25 == 0 {
			keys := make([]int, 0, len(ref))
			for rk := range ref {
				keys = append(keys, rk)
			}
			sort.Ints(keys)

			for idx, rk := range keys {
				gv, ok := sl.Get(rk)
				if !ok || gv != ref[rk] {
					panic("get mismatch")
				}
				r, ok := sl.Rank(rk)
				if !ok || r != idx {
					panic(fmt.Sprintf("rank mismatch for %d: got %d want %d", rk, r, idx))
				}
				sk, sv, ok := sl.Select(idx)
				if !ok || sk != rk || sv != ref[rk] {
					panic(fmt.Sprintf("select mismatch at %d: got (%d,%d) want (%d,%d)", idx, sk, sv, rk, ref[rk]))
				}
			}

			lo, hi := 30, 120
			var gotRange []int
			sl.Range(lo, hi, func(k, v int) bool {
				if v != ref[k] {
					panic("range value mismatch")
				}
				gotRange = append(gotRange, k)
				return true
			})
			var expRange []int
			for _, rk := range keys {
				if rk >= lo && rk <= hi {
					expRange = append(expRange, rk)
				}
			}
			if len(gotRange) != len(expRange) {
				panic("range length mismatch")
			}
			for i := range gotRange {
				if gotRange[i] != expRange[i] {
					panic("range element mismatch")
				}
			}
		}
	}

	// Verify missing key queries
	if _, ok := sl.Get(9999); ok {
		panic("unexpected key found")
	}
	if _, ok := sl.Rank(9999); ok {
		panic("unexpected rank found")
	}
	if _, _, ok := sl.Select(sl.Len()); ok {
		panic("unexpected select at Len()")
	}

	fmt.Println("OK: projects/p084_skiplist_map")
}
