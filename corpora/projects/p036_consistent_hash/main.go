package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"sort"
)

type vnode struct {
	hash uint64
	node string
}

type hashRing struct {
	replicas int
	ring     []vnode
	nodes    map[string]bool
	loads    map[string]int
	total    int
	factor   float64 // bounded-load ceiling factor (e.g. 1.25)
}

func newHashRing(replicas int, factor float64) *hashRing {
	return &hashRing{
		replicas: replicas,
		nodes:    make(map[string]bool),
		loads:    make(map[string]int),
		factor:   factor,
	}
}

func hash64(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	x := h.Sum64()
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

func (r *hashRing) AddNode(node string) {
	if r.nodes[node] {
		return
	}
	r.nodes[node] = true
	for i := 0; i < r.replicas; i++ {
		h := hash64(fmt.Sprintf("%s#%d", node, i))
		r.ring = append(r.ring, vnode{hash: h, node: node})
	}
	sort.Slice(r.ring, func(i, j int) bool {
		if r.ring[i].hash != r.ring[j].hash {
			return r.ring[i].hash < r.ring[j].hash
		}
		return r.ring[i].node < r.ring[j].node
	})
}

func (r *hashRing) RemoveNode(node string) {
	if !r.nodes[node] {
		return
	}
	delete(r.nodes, node)
	delete(r.loads, node)
	filtered := r.ring[:0]
	for _, vn := range r.ring {
		if vn.node != node {
			filtered = append(filtered, vn)
		}
	}
	r.ring = filtered
}

func (r *hashRing) Get(key string) string {
	if len(r.ring) == 0 {
		panic("empty ring")
	}
	h := hash64(key)
	idx := sort.Search(len(r.ring), func(i int) bool { return r.ring[i].hash >= h })
	if idx == len(r.ring) {
		idx = 0
	}
	return r.ring[idx].node
}

// GetBounded assigns a key to the first clockwise node whose load is below ceil(avgLoad * factor).
func (r *hashRing) GetBounded(key string) string {
	if len(r.ring) == 0 {
		panic("empty ring")
	}
	r.total++
	avg := float64(r.total) / float64(len(r.nodes))
	capLoad := int(math.Ceil(avg * r.factor))
	if capLoad < 1 {
		capLoad = 1
	}

	h := hash64(key)
	start := sort.Search(len(r.ring), func(i int) bool { return r.ring[i].hash >= h })
	for off := 0; off < len(r.ring); off++ {
		nd := r.ring[(start+off)%len(r.ring)].node
		if r.loads[nd] < capLoad {
			r.loads[nd]++
			return nd
		}
	}
	// Fallback to primary if all at cap.
	nd := r.ring[start%len(r.ring)].node
	r.loads[nd]++
	return nd
}

func main() {
	ring := newHashRing(128, 1.25)
	nodes := []string{"node-a", "node-b", "node-c", "node-d", "node-e"}
	for _, n := range nodes {
		ring.AddNode(n)
	}

	const numKeys = 5000
	before := make([]string, numKeys)
	counts := make(map[string]int)
	for i := 0; i < numKeys; i++ {
		k := fmt.Sprintf("user:%05d", i)
		owner := ring.Get(k)
		before[i] = owner
		counts[owner]++
	}

	// Verify reasonable distribution across 5 nodes (~1000 each, within +/-25%).
	for _, n := range nodes {
		if counts[n] < 750 || counts[n] > 1250 {
			panic(fmt.Sprintf("imbalanced node %s: %d keys", n, counts[n]))
		}
	}

	// Add a 6th node and verify minimal key movement (~1/6 = 16.7%, assert < 25%).
	ring.AddNode("node-f")
	moved := 0
	for i := 0; i < numKeys; i++ {
		k := fmt.Sprintf("user:%05d", i)
		if ring.Get(k) != before[i] {
			moved++
		}
	}
	moveFrac := float64(moved) / float64(numKeys)
	if moveFrac > 0.25 || moveFrac < 0.08 {
		panic(fmt.Sprintf("unexpected key movement fraction: %.3f", moveFrac))
	}

	// Verify bounded-load assignment respects ceiling even under skewed hot keys.
	bounded := newHashRing(64, 1.20)
	for _, n := range nodes {
		bounded.AddNode(n)
	}
	for i := 0; i < 1000; i++ {
		// Intentionally skewed: half the requests hit the exact same hot key!
		if i%2 == 0 {
			bounded.GetBounded("hot-key")
		} else {
			bounded.GetBounded(fmt.Sprintf("req-%d", i))
		}
	}
	maxCap := int(math.Ceil((1000.0 / 5.0) * 1.20))
	for _, n := range nodes {
		if bounded.loads[n] > maxCap {
			panic(fmt.Sprintf("bounded load exceeded on %s: %d > %d", n, bounded.loads[n], maxCap))
		}
	}

	// Remove node-f and confirm all keys return to original owners.
	ring.RemoveNode("node-f")
	for i := 0; i < numKeys; i++ {
		k := fmt.Sprintf("user:%05d", i)
		if ring.Get(k) != before[i] {
			panic("removing added node did not restore original mapping")
		}
	}

	fmt.Println("OK: projects/p036_consistent_hash")
}
