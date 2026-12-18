package main

import (
	"bytes"
	"container/heap"
	"encoding/binary"
	"fmt"
	"sort"
)

type huffNode struct {
	sym   int
	freq  int
	left  *huffNode
	right *huffNode
}

type nodeHeap []*huffNode

func (h nodeHeap) Len() int { return len(h) }
func (h nodeHeap) Less(i, j int) bool {
	if h[i].freq != h[j].freq {
		return h[i].freq < h[j].freq
	}
	return h[i].sym < h[j].sym
}
func (h nodeHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *nodeHeap) Push(x any)   { *h = append(*h, x.(*huffNode)) }
func (h *nodeHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func buildCodeLengths(data []byte) [256]byte {
	var freq [256]int
	for _, b := range data {
		freq[b]++
	}
	var h nodeHeap
	for sym, f := range freq {
		if f > 0 {
			h = append(h, &huffNode{sym: sym, freq: f})
		}
	}
	var lengths [256]byte
	if len(h) == 0 {
		return lengths
	}
	if len(h) == 1 {
		lengths[h[0].sym] = 1
		return lengths
	}
	heap.Init(&h)
	for h.Len() > 1 {
		a := heap.Pop(&h).(*huffNode)
		b := heap.Pop(&h).(*huffNode)
		parent := &huffNode{sym: min(a.sym, b.sym), freq: a.freq + b.freq, left: a, right: b}
		heap.Push(&h, parent)
	}
	root := h[0]
	var walk func(n *huffNode, depth byte)
	walk = func(n *huffNode, depth byte) {
		if n.left == nil && n.right == nil {
			lengths[n.sym] = depth
			return
		}
		walk(n.left, depth+1)
		walk(n.right, depth+1)
	}
	walk(root, 0)
	return lengths
}

type symCode struct {
	sym  byte
	bits uint32
	len  byte
}

func buildCanonicalCodes(lengths [256]byte) [256]symCode {
	type pair struct {
		sym byte
		len byte
	}
	var active []pair
	for s, l := range lengths {
		if l > 0 {
			active = append(active, pair{sym: byte(s), len: l})
		}
	}
	sort.Slice(active, func(i, j int) bool {
		if active[i].len != active[j].len {
			return active[i].len < active[j].len
		}
		return active[i].sym < active[j].sym
	})

	var codes [256]symCode
	var code uint32
	var prevLen byte
	for _, p := range active {
		if prevLen > 0 {
			code = (code + 1) << (p.len - prevLen)
		}
		codes[p.sym] = symCode{sym: p.sym, bits: code, len: p.len}
		prevLen = p.len
	}
	return codes
}

type bitWriter struct {
	buf   bytes.Buffer
	cur   byte
	nbits uint8
}

func (bw *bitWriter) writeBits(bits uint32, n byte) {
	for i := int(n) - 1; i >= 0; i-- {
		bw.cur = (bw.cur << 1) | byte((bits>>uint(i))&1)
		bw.nbits++
		if bw.nbits == 8 {
			bw.buf.WriteByte(bw.cur)
			bw.cur = 0
			bw.nbits = 0
		}
	}
}

func (bw *bitWriter) flush() []byte {
	if bw.nbits > 0 {
		bw.buf.WriteByte(bw.cur << (8 - bw.nbits))
		bw.cur = 0
		bw.nbits = 0
	}
	return bw.buf.Bytes()
}

func Compress(data []byte) []byte {
	var out bytes.Buffer
	var hdr [4]byte
	binary.LittleEndian.PutUint32(hdr[:], uint32(len(data)))
	out.Write(hdr[:])
	if len(data) == 0 {
		return out.Bytes()
	}

	lengths := buildCodeLengths(data)
	out.Write(lengths[:])

	codes := buildCanonicalCodes(lengths)
	var bw bitWriter
	for _, b := range data {
		c := codes[b]
		bw.writeBits(c.bits, c.len)
	}
	out.Write(bw.flush())
	return out.Bytes()
}

type decNode struct {
	left, right *decNode
	sym         byte
	isLeaf      bool
}

func Decompress(data []byte) ([]byte, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("truncated header")
	}
	origLen := int(binary.LittleEndian.Uint32(data[:4]))
	if origLen == 0 {
		return []byte{}, nil
	}
	if len(data) < 4+256 {
		return nil, fmt.Errorf("truncated code length table")
	}
	var lengths [256]byte
	copy(lengths[:], data[4:260])
	codes := buildCanonicalCodes(lengths)

	root := &decNode{}
	for _, c := range codes {
		if c.len == 0 {
			continue
		}
		cur := root
		for i := int(c.len) - 1; i >= 0; i-- {
			bit := (c.bits >> uint(i)) & 1
			if bit == 0 {
				if cur.left == nil {
					cur.left = &decNode{}
				}
				cur = cur.left
			} else {
				if cur.right == nil {
					cur.right = &decNode{}
				}
				cur = cur.right
			}
		}
		cur.isLeaf = true
		cur.sym = c.sym
	}

	bits := data[260:]
	out := make([]byte, 0, origLen)
	bitPos := 0
	for len(out) < origLen {
		cur := root
		for !cur.isLeaf {
			byteIdx := bitPos >> 3
			if byteIdx >= len(bits) {
				return nil, fmt.Errorf("unexpected eof in bitstream")
			}
			b := (bits[byteIdx] >> uint(7-(bitPos&7))) & 1
			bitPos++
			if b == 0 {
				cur = cur.left
			} else {
				cur = cur.right
			}
			if cur == nil {
				return nil, fmt.Errorf("invalid huffman code")
			}
		}
		out = append(out, cur.sym)
	}
	return out, nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// 1. Skewed English prose
	prose := bytes.Repeat([]byte("canonical huffman coding assigns shorter bitstrings to frequent symbols in a deterministic order. "), 40)
	comp := Compress(prose)
	assert(len(comp) < len(prose)*7/10, "prose should compress well")
	dec, err := Decompress(comp)
	assert(err == nil && bytes.Equal(dec, prose), "prose round-trip")

	// 2. Single-symbol repeated input (1 bit per symbol)
	ones := bytes.Repeat([]byte{'Z'}, 1000)
	comp1 := Compress(ones)
	assert(len(comp1) == 4+256+125, "single symbol exact size")
	dec1, err := Decompress(comp1)
	assert(err == nil && bytes.Equal(dec1, ones), "single symbol round-trip")

	// 3. Empty and all-256-byte inputs
	allBytes := make([]byte, 256*4)
	for i := range allBytes {
		allBytes[i] = byte(i)
	}
	for _, sample := range [][]byte{{}, {0x00}, allBytes} {
		c := Compress(sample)
		d, err := Decompress(c)
		assert(err == nil && bytes.Equal(d, sample), "edge case round-trip")
	}

	fmt.Println("OK: projects/p073_huffman_codec")
}
