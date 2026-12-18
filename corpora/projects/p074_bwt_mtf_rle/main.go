package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sort"
)

// BWTForward computes the Burrows-Wheeler Transform and primary index.
func BWTForward(src []byte) ([]byte, int) {
	n := len(src)
	if n == 0 {
		return nil, 0
	}
	rot := make([]int, n)
	for i := range rot {
		rot[i] = i
	}
	sort.Slice(rot, func(i, j int) bool {
		a, b := rot[i], rot[j]
		for k := 0; k < n; k++ {
			ca := src[(a+k)%n]
			cb := src[(b+k)%n]
			if ca != cb {
				return ca < cb
			}
		}
		return a < b
	})

	out := make([]byte, n)
	primary := 0
	for i, r := range rot {
		if r == 0 {
			primary = i
		}
		out[i] = src[(r+n-1)%n]
	}
	return out, primary
}

// BWTInverse recovers the original bytes in O(N) using LF-mapping.
func BWTInverse(last []byte, primary int) []byte {
	n := len(last)
	if n == 0 {
		return []byte{}
	}
	var counts [256]int
	rank := make([]int, n)
	for i, b := range last {
		rank[i] = counts[b]
		counts[b]++
	}
	var firstOcc [256]int
	total := 0
	for c := 0; c < 256; c++ {
		firstOcc[c] = total
		total += counts[c]
	}

	out := make([]byte, n)
	idx := primary
	for i := n - 1; i >= 0; i-- {
		b := last[idx]
		out[i] = b
		idx = firstOcc[b] + rank[idx]
	}
	return out
}

// MTFEncode applies Move-To-Front encoding.
func MTFEncode(src []byte) []byte {
	var table [256]byte
	for i := 0; i < 256; i++ {
		table[i] = byte(i)
	}
	out := make([]byte, len(src))
	for i, b := range src {
		pos := 0
		for table[pos] != b {
			pos++
		}
		out[i] = byte(pos)
		copy(table[1:pos+1], table[0:pos])
		table[0] = b
	}
	return out
}

// MTFDecode reverses Move-To-Front encoding.
func MTFDecode(src []byte) []byte {
	var table [256]byte
	for i := 0; i < 256; i++ {
		table[i] = byte(i)
	}
	out := make([]byte, len(src))
	for i, pos := range src {
		p := int(pos)
		b := table[p]
		out[i] = b
		copy(table[1:p+1], table[0:p])
		table[0] = b
	}
	return out
}

// RLEEncode uses run-of-2+ trigger: any 2 consecutive identical bytes are followed by extra count (0..255).
func RLEEncode(src []byte) []byte {
	var out bytes.Buffer
	i := 0
	for i < len(src) {
		b := src[i]
		if i+1 < len(src) && src[i+1] == b {
			out.WriteByte(b)
			out.WriteByte(b)
			i += 2
			extra := 0
			for i < len(src) && src[i] == b && extra < 255 {
				extra++
				i++
			}
			out.WriteByte(byte(extra))
		} else {
			out.WriteByte(b)
			i++
		}
	}
	return out.Bytes()
}

// RLEDecode reverses RLEEncode.
func RLEDecode(src []byte) ([]byte, error) {
	var out bytes.Buffer
	i := 0
	for i < len(src) {
		b := src[i]
		if i+1 < len(src) && src[i+1] == b {
			if i+2 >= len(src) {
				return nil, fmt.Errorf("truncated RLE count")
			}
			extra := int(src[i+2])
			for k := 0; k < 2+extra; k++ {
				out.WriteByte(b)
			}
			i += 3
		} else {
			out.WriteByte(b)
			i++
		}
	}
	return out.Bytes(), nil
}

func PipelineCompress(src []byte) []byte {
	bwt, primary := BWTForward(src)
	mtf := MTFEncode(bwt)
	rle := RLEEncode(mtf)
	out := make([]byte, 4+len(rle))
	binary.LittleEndian.PutUint32(out[:4], uint32(primary))
	copy(out[4:], rle)
	return out
}

func PipelineDecompress(data []byte) ([]byte, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("truncated header")
	}
	primary := int(binary.LittleEndian.Uint32(data[:4]))
	mtf, err := RLEDecode(data[4:])
	if err != nil {
		return nil, err
	}
	bwt := MTFDecode(mtf)
	return BWTInverse(bwt, primary), nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// Classic BWT example
	bwt, idx := BWTForward([]byte("BANANA"))
	assert(string(bwt) == "NNBAAA" && idx == 3, "BANANA BWT")
	assert(string(BWTInverse(bwt, idx)) == "BANANA", "BANANA inverse")

	// Full pipeline compression test on structured repetitive text
	sample := bytes.Repeat([]byte("mississippi_banana_abracadabra_"), 40)
	comp := PipelineCompress(sample)
	assert(len(comp) < len(sample)/4, "BWT+MTF+RLE achieves strong compression")
	dec, err := PipelineDecompress(comp)
	assert(err == nil && bytes.Equal(dec, sample), "full pipeline round-trip")

	// Edge cases
	for _, tc := range [][]byte{{}, {0x00}, {0xFF, 0xFF}, []byte("a"), []byte("abcdefg"), bytes.Repeat([]byte{0x00}, 300)} {
		c := PipelineCompress(tc)
		d, err := PipelineDecompress(c)
		assert(err == nil && bytes.Equal(d, tc), "edge case round-trip")
	}

	fmt.Println("OK: projects/p074_bwt_mtf_rle")
}
