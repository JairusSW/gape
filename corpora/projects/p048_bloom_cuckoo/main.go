package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/bits"
)

func mix64(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

func hashPair(s string) (uint64, uint64) {
	h1 := fnv.New64a()
	h1.Write([]byte(s))
	a := mix64(h1.Sum64())
	h2 := fnv.New64()
	h2.Write([]byte("salt:" + s))
	b := mix64(h2.Sum64())
	return a, b
}

// 1. Bloom Filter
type bloomFilter struct {
	bits []uint64
	m    uint64
	k    uint64
}

func newBloom(m, k uint64) *bloomFilter {
	return &bloomFilter{bits: make([]uint64, (m+63)/64), m: m, k: k}
}

func (bf *bloomFilter) Add(s string) {
	h1, h2 := hashPair(s)
	for i := uint64(0); i < bf.k; i++ {
		pos := (h1 + i*h2) % bf.m
		bf.bits[pos/64] |= 1 << (pos % 64)
	}
}

func (bf *bloomFilter) Contains(s string) bool {
	h1, h2 := hashPair(s)
	for i := uint64(0); i < bf.k; i++ {
		pos := (h1 + i*h2) % bf.m
		if bf.bits[pos/64]&(1<<(pos%64)) == 0 {
			return false
		}
	}
	return true
}

// 2. Counting Bloom Filter (supports Delete)
type countingBloom struct {
	cnt []uint16
	m   uint64
	k   uint64
}

func newCountingBloom(m, k uint64) *countingBloom {
	return &countingBloom{cnt: make([]uint16, m), m: m, k: k}
}

func (cb *countingBloom) Add(s string) {
	h1, h2 := hashPair(s)
	for i := uint64(0); i < cb.k; i++ {
		cb.cnt[(h1+i*h2)%cb.m]++
	}
}

func (cb *countingBloom) Delete(s string) {
	if !cb.Contains(s) {
		return
	}
	h1, h2 := hashPair(s)
	for i := uint64(0); i < cb.k; i++ {
		pos := (h1 + i*h2) % cb.m
		if cb.cnt[pos] > 0 {
			cb.cnt[pos]--
		}
	}
}

func (cb *countingBloom) Contains(s string) bool {
	h1, h2 := hashPair(s)
	for i := uint64(0); i < cb.k; i++ {
		if cb.cnt[(h1+i*h2)%cb.m] == 0 {
			return false
		}
	}
	return true
}

// 3. Cuckoo Filter (4 slots per bucket, 8-bit fingerprints)
type cuckooFilter struct {
	buckets [][4]uint8
	mask    uint64
}

func newCuckoo(numBucketsPow2 uint64) *cuckooFilter {
	return &cuckooFilter{
		buckets: make([][4]uint8, numBucketsPow2),
		mask:    numBucketsPow2 - 1,
	}
}

func (cf *cuckooFilter) fpAndIndex(s string) (uint8, uint64, uint64) {
	h1, h2 := hashPair(s)
	fp := uint8(h2 & 0xFF)
	if fp == 0 {
		fp = 1
	}
	i1 := h1 & cf.mask
	i2 := (i1 ^ (uint64(fp) * 0x5bd1e995)) & cf.mask
	return fp, i1, i2
}

func (cf *cuckooFilter) Insert(s string) bool {
	fp, i1, i2 := cf.fpAndIndex(s)
	for _, idx := range []uint64{i1, i2} {
		for slot := 0; slot < 4; slot++ {
			if cf.buckets[idx][slot] == 0 {
				cf.buckets[idx][slot] = fp
				return true
			}
		}
	}
	idx := i1
	for kick := 0; kick < 200; kick++ {
		slot := kick % 4
		fp, cf.buckets[idx][slot] = cf.buckets[idx][slot], fp
		idx = (idx ^ (uint64(fp) * 0x5bd1e995)) & cf.mask
		for j := 0; j < 4; j++ {
			if cf.buckets[idx][j] == 0 {
				cf.buckets[idx][j] = fp
				return true
			}
		}
	}
	return false
}

func (cf *cuckooFilter) Contains(s string) bool {
	fp, i1, i2 := cf.fpAndIndex(s)
	for _, idx := range []uint64{i1, i2} {
		for slot := 0; slot < 4; slot++ {
			if cf.buckets[idx][slot] == fp {
				return true
			}
		}
	}
	return false
}

func (cf *cuckooFilter) Delete(s string) bool {
	fp, i1, i2 := cf.fpAndIndex(s)
	for _, idx := range []uint64{i1, i2} {
		for slot := 0; slot < 4; slot++ {
			if cf.buckets[idx][slot] == fp {
				cf.buckets[idx][slot] = 0
				return true
			}
		}
	}
	return false
}

// 4. HyperLogLog (p=10 -> m=1024 registers)
type hll struct {
	p    uint8
	m    uint64
	regs []uint8
}

func newHLL(p uint8) *hll {
	m := uint64(1) << p
	return &hll{p: p, m: m, regs: make([]uint8, m)}
}

func (h *hll) Add(s string) {
	x, _ := hashPair(s)
	idx := x >> (64 - h.p)
	w := x << h.p
	rho := uint8(bits.LeadingZeros64(w) + 1)
	if rho > h.regs[idx] {
		h.regs[idx] = rho
	}
}

func (h *hll) Estimate() float64 {
	sum := 0.0
	zeros := 0
	for _, r := range h.regs {
		sum += math.Pow(2, -float64(r))
		if r == 0 {
			zeros++
		}
	}
	mf := float64(h.m)
	alpha := 0.7213 / (1.0 + 1.079/mf)
	est := alpha * mf * mf / sum
	if est <= 2.5*mf && zeros > 0 {
		est = mf * math.Log(mf/float64(zeros))
	}
	return est
}

// 5. Count-Min Sketch
type countMin struct {
	d, w  uint64
	table [][]uint64
}

func newCountMin(d, w uint64) *countMin {
	t := make([][]uint64, d)
	for i := range t {
		t[i] = make([]uint64, w)
	}
	return &countMin{d: d, w: w, table: t}
}

func (cm *countMin) Add(s string, count uint64) {
	h1, h2 := hashPair(s)
	for r := uint64(0); r < cm.d; r++ {
		cm.table[r][(h1+r*h2)%cm.w] += count
	}
}

func (cm *countMin) Estimate(s string) uint64 {
	h1, h2 := hashPair(s)
	minVal := ^uint64(0)
	for r := uint64(0); r < cm.d; r++ {
		if v := cm.table[r][(h1+r*h2)%cm.w]; v < minVal {
			minVal = v
		}
	}
	return minVal
}

func main() {
	// Bloom & Counting Bloom
	bf := newBloom(4096, 5)
	cb := newCountingBloom(4096, 5)
	cf := newCuckoo(256)

	for i := 0; i < 300; i++ {
		k := fmt.Sprintf("item-%d", i)
		bf.Add(k)
		cb.Add(k)
		if !cf.Insert(k) {
			panic("cuckoo insert failed")
		}
	}
	// Zero false negatives.
	for i := 0; i < 300; i++ {
		k := fmt.Sprintf("item-%d", i)
		if !bf.Contains(k) || !cb.Contains(k) || !cf.Contains(k) {
			panic("false negative detected")
		}
	}
	// Delete from Counting Bloom and Cuckoo.
	cb.Delete("item-42")
	if cb.Contains("item-42") {
		panic("counting bloom delete failed")
	}
	if !cf.Delete("item-42") || cf.Contains("item-42") {
		panic("cuckoo delete failed")
	}
	// False positive rate check on unseen keys.
	fps := 0
	for i := 1000; i < 1500; i++ {
		if bf.Contains(fmt.Sprintf("unseen-%d", i)) {
			fps++
		}
	}
	if fps > 40 {
		panic(fmt.Sprintf("bloom FP rate too high: %d/500", fps))
	}

	// HyperLogLog cardinality check (5000 unique items, duplicates ignored).
	h := newHLL(10)
	for i := 0; i < 5000; i++ {
		k := fmt.Sprintf("user-%d", i)
		h.Add(k)
		h.Add(k) // duplicate
	}
	est := h.Estimate()
	if math.Abs(est-5000.0)/5000.0 > 0.10 {
		panic(fmt.Sprintf("HLL estimate out of range: %.1f", est))
	}

	// Count-Min Sketch heavy-hitter check.
	cm := newCountMin(4, 256)
	cm.Add("heavy", 500)
	for i := 0; i < 200; i++ {
		cm.Add(fmt.Sprintf("noise-%d", i), 1)
	}
	estHeavy := cm.Estimate("heavy")
	if estHeavy < 500 || estHeavy > 520 {
		panic(fmt.Sprintf("CMS heavy estimate out of range: %d", estHeavy))
	}

	fmt.Println("OK: projects/p048_bloom_cuckoo")
}
