package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"sort"
)

type merkleNode struct {
	hash  [32]byte
	left  *merkleNode
	right *merkleNode
	start int // leaf index range [start, end)
	end   int
}

type proofStep struct {
	sibling [32]byte
	isRight bool // true if sibling is on the right
}

func hashLeaf(k, v string) [32]byte {
	h := sha256.New()
	h.Write([]byte{0x00})
	h.Write([]byte(k))
	h.Write([]byte{0x00})
	h.Write([]byte(v))
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func hashInternal(l, r [32]byte) [32]byte {
	h := sha256.New()
	h.Write([]byte{0x01})
	h.Write(l[:])
	h.Write(r[:])
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

type kvPair struct {
	key string
	val string
}

type merkleTree struct {
	items []kvPair
	root  *merkleNode
}

func buildMerkleTree(data map[string]string) *merkleTree {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	items := make([]kvPair, len(keys))
	for i, k := range keys {
		items[i] = kvPair{key: k, val: data[k]}
	}
	var build func(lo, hi int) *merkleNode
	build = func(lo, hi int) *merkleNode {
		if hi-lo == 1 {
			return &merkleNode{
				hash:  hashLeaf(items[lo].key, items[lo].val),
				start: lo,
				end:   hi,
			}
		}
		mid := lo + (hi-lo)/2
		left := build(lo, mid)
		right := build(mid, hi)
		return &merkleNode{
			hash:  hashInternal(left.hash, right.hash),
			left:  left,
			right: right,
			start: lo,
			end:   hi,
		}
	}
	var root *merkleNode
	if len(items) > 0 {
		root = build(0, len(items))
	}
	return &merkleTree{items: items, root: root}
}

func (t *merkleTree) Proof(idx int) []proofStep {
	var steps []proofStep
	var walk func(n *merkleNode)
	walk = func(n *merkleNode) {
		if n.end-n.start == 1 {
			return
		}
		if idx < n.left.end {
			walk(n.left)
			steps = append(steps, proofStep{sibling: n.right.hash, isRight: true})
		} else {
			walk(n.right)
			steps = append(steps, proofStep{sibling: n.left.hash, isRight: false})
		}
	}
	walk(t.root)
	return steps
}

func verifyProof(k, v string, rootHash [32]byte, proof []proofStep) bool {
	cur := hashLeaf(k, v)
	for _, st := range proof {
		if st.isRight {
			cur = hashInternal(cur, st.sibling)
		} else {
			cur = hashInternal(st.sibling, cur)
		}
	}
	return bytes.Equal(cur[:], rootHash[:])
}

// Diff compares two Merkle trees with identical key sets and returns differing leaf indices,
// along with the number of node hash comparisons performed.
func diffTrees(a, b *merkleTree) ([]int, int) {
	var diffs []int
	compared := 0
	var walk func(na, nb *merkleNode)
	walk = func(na, nb *merkleNode) {
		compared++
		if na.hash == nb.hash {
			return // identical subtree skipped in O(1)!
		}
		if na.end-na.start == 1 {
			diffs = append(diffs, na.start)
			return
		}
		walk(na.left, nb.left)
		walk(na.right, nb.right)
	}
	if a.root != nil && b.root != nil {
		walk(a.root, b.root)
	}
	return diffs, compared
}

func main() {
	const N = 256
	dsA := make(map[string]string, N)
	dsB := make(map[string]string, N)
	for i := 0; i < N; i++ {
		k := fmt.Sprintf("key-%04d", i)
		v := fmt.Sprintf("val-%04d", i)
		dsA[k] = v
		dsB[k] = v
	}

	// Mutate 3 keys in dsB.
	dsB["key-0013"] = "MODIFIED-13"
	dsB["key-0127"] = "MODIFIED-127"
	dsB["key-0240"] = "MODIFIED-240"

	tA := buildMerkleTree(dsA)
	tB := buildMerkleTree(dsB)

	if tA.root.hash == tB.root.hash {
		panic("diverging datasets must have different Merkle roots")
	}

	// Verify inclusion proof for a valid entry and reject a tampered value.
	proof := tA.Proof(42)
	if !verifyProof("key-0042", "val-0042", tA.root.hash, proof) {
		panic("valid inclusion proof rejected")
	}
	if verifyProof("key-0042", "tampered", tA.root.hash, proof) {
		panic("tampered inclusion proof accepted")
	}

	// Diff sync should pinpoint exactly the 3 modified keys while inspecting far fewer than 256 nodes.
	diffs, compared := diffTrees(tA, tB)
	if len(diffs) != 3 || diffs[0] != 13 || diffs[1] != 127 || diffs[2] != 240 {
		panic(fmt.Sprintf("unexpected diff indices: %v", diffs))
	}
	if compared >= N/3 {
		panic(fmt.Sprintf("diff inspected too many nodes: %d for N=%d", compared, N))
	}

	// Apply synced keys from B to A and confirm roots now match.
	for _, idx := range diffs {
		k := tB.items[idx].key
		dsA[k] = dsB[k]
	}
	tASynced := buildMerkleTree(dsA)
	if tASynced.root.hash != tB.root.hash {
		panic("roots did not match after Merkle diff sync")
	}

	fmt.Println("OK: projects/p049_merkle_tree")
}
