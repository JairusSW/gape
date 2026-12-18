package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

const (
	stateBits = 32
	fullRange = uint64(1) << stateBits
	halfRange = fullRange >> 1
	qtrRange  = halfRange >> 1
	maxTotal  = 1 << 14
)

type adaptiveModel struct {
	freq  [256]uint32
	total uint32
}

func newAdaptiveModel() *adaptiveModel {
	m := &adaptiveModel{total: 256}
	for i := range m.freq {
		m.freq[i] = 1
	}
	return m
}

func (m *adaptiveModel) symRange(sym byte) (lo, hi uint32) {
	for i := 0; i < int(sym); i++ {
		lo += m.freq[i]
	}
	return lo, lo + m.freq[sym]
}

func (m *adaptiveModel) findSym(val uint32) (sym byte, lo, hi uint32) {
	var acc uint32
	for i := 0; i < 256; i++ {
		next := acc + m.freq[i]
		if val < next {
			return byte(i), acc, next
		}
		acc = next
	}
	panic("arithmetic value out of range")
}

func (m *adaptiveModel) update(sym byte) {
	m.freq[sym] += 4
	m.total += 4
	if m.total >= maxTotal {
		m.total = 0
		for i := range m.freq {
			m.freq[i] = (m.freq[i] + 1) >> 1
			m.total += m.freq[i]
		}
	}
}

type bitOut struct {
	buf   bytes.Buffer
	cur   byte
	nbits uint8
}

func (b *bitOut) writeBit(bit uint64) {
	b.cur = (b.cur << 1) | byte(bit&1)
	b.nbits++
	if b.nbits == 8 {
		b.buf.WriteByte(b.cur)
		b.cur = 0
		b.nbits = 0
	}
}

func (b *bitOut) flush() []byte {
	if b.nbits > 0 {
		b.buf.WriteByte(b.cur << (8 - b.nbits))
		b.cur = 0
		b.nbits = 0
	}
	return b.buf.Bytes()
}

func Compress(src []byte) []byte {
	var out bytes.Buffer
	var hdr [4]byte
	binary.LittleEndian.PutUint32(hdr[:], uint32(len(src)))
	out.Write(hdr[:])
	if len(src) == 0 {
		return out.Bytes()
	}

	model := newAdaptiveModel()
	low := uint64(0)
	high := fullRange - 1
	pending := 0
	var bw bitOut

	emitWithPending := func(bit uint64) {
		bw.writeBit(bit)
		for pending > 0 {
			bw.writeBit(bit ^ 1)
			pending--
		}
	}

	for _, sym := range src {
		rng := high - low + 1
		sLo, sHi := model.symRange(sym)
		tot := uint64(model.total)
		high = low + (rng*uint64(sHi))/tot - 1
		low = low + (rng*uint64(sLo))/tot

		for {
			if high < halfRange {
				emitWithPending(0)
			} else if low >= halfRange {
				emitWithPending(1)
				low -= halfRange
				high -= halfRange
			} else if low >= qtrRange && high < 3*qtrRange {
				pending++
				low -= qtrRange
				high -= qtrRange
			} else {
				break
			}
			low <<= 1
			high = (high << 1) | 1
		}
		model.update(sym)
	}

	// Flush final bits
	pending++
	if low < qtrRange {
		emitWithPending(0)
	} else {
		emitWithPending(1)
	}
	out.Write(bw.flush())
	return out.Bytes()
}

type bitIn struct {
	data []byte
	pos  int
}

func (b *bitIn) readBit() uint64 {
	byteIdx := b.pos >> 3
	if byteIdx >= len(b.data) {
		b.pos++
		return 0
	}
	bit := (b.data[byteIdx] >> uint(7-(b.pos&7))) & 1
	b.pos++
	return uint64(bit)
}

func Decompress(data []byte) ([]byte, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("truncated header")
	}
	origLen := int(binary.LittleEndian.Uint32(data[:4]))
	if origLen == 0 {
		return []byte{}, nil
	}

	br := &bitIn{data: data[4:]}
	var code uint64
	for i := 0; i < stateBits; i++ {
		code = (code << 1) | br.readBit()
	}

	model := newAdaptiveModel()
	low := uint64(0)
	high := fullRange - 1
	out := make([]byte, origLen)

	for i := 0; i < origLen; i++ {
		rng := high - low + 1
		tot := uint64(model.total)
		val := uint32(((code-low+1)*tot - 1) / rng)
		sym, sLo, sHi := model.findSym(val)
		out[i] = sym

		high = low + (rng*uint64(sHi))/tot - 1
		low = low + (rng*uint64(sLo))/tot

		for {
			if high < halfRange {
				// nothing
			} else if low >= halfRange {
				code -= halfRange
				low -= halfRange
				high -= halfRange
			} else if low >= qtrRange && high < 3*qtrRange {
				code -= qtrRange
				low -= qtrRange
				high -= qtrRange
			} else {
				break
			}
			low <<= 1
			high = (high << 1) | 1
			code = (code << 1) | br.readBit()
		}
		model.update(sym)
	}
	return out, nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// 1. Highly skewed binary source (~90% 'a', 10% 'b') -> compresses well below 1 bit/symbol!
	skewed := make([]byte, 4000)
	for i := range skewed {
		if i%10 == 0 {
			skewed[i] = 'b'
		} else {
			skewed[i] = 'a'
		}
	}
	comp := Compress(skewed)
	// Huffman cannot beat 1 bit/byte (500 bytes); range coding should easily beat 350 bytes!
	assert(len(comp) < 350, fmt.Sprintf("sub-1-bit compression expected, got %d bytes", len(comp)))
	dec, err := Decompress(comp)
	assert(err == nil && bytes.Equal(dec, skewed), "skewed round-trip")

	// 2. English prose
	prose := bytes.Repeat([]byte("order-0 adaptive range coding tracks symbol probabilities dynamically! "), 40)
	compP := Compress(prose)
	assert(len(compP) < len(prose)*7/10, "prose compression")
	decP, err := Decompress(compP)
	assert(err == nil && bytes.Equal(decP, prose), "prose round-trip")

	// 3. Edge cases: empty, 1-byte, pseudo-random
	rnd := make([]byte, 1024)
	x := uint32(0x12345678)
	for i := range rnd {
		x ^= x << 13
		x ^= x >> 17
		x ^= x << 5
		rnd[i] = byte(x)
	}
	for _, sample := range [][]byte{{}, {0xAB}, rnd} {
		c := Compress(sample)
		d, err := Decompress(c)
		assert(err == nil && bytes.Equal(d, sample), "edge case round-trip")
	}

	fmt.Println("OK: projects/p075_range_coder")
}
