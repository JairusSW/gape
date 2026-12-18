package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

const (
	windowSize = 32768
	minMatch   = 3
	maxMatch   = 258
	hashBits   = 15
	hashSize   = 1 << hashBits
	hashMask   = hashSize - 1
	maxChain   = 64
)

func hash3(b []byte, pos int) int {
	v := (uint32(b[pos]) << 16) | (uint32(b[pos+1]) << 8) | uint32(b[pos+2])
	return int((v * 2654435761) >> (32 - hashBits))
}

type token struct {
	isMatch bool
	lit     byte
	dist    uint16
	length  uint16
}

func Compress(src []byte) []byte {
	var out bytes.Buffer
	var hdr [4]byte
	binary.LittleEndian.PutUint32(hdr[:], uint32(len(src)))
	out.Write(hdr[:])
	if len(src) == 0 {
		return out.Bytes()
	}

	head := make([]int, hashSize)
	for i := range head {
		head[i] = -1
	}
	prev := make([]int, len(src))

	var tokens []token
	pos := 0
	for pos < len(src) {
		bestLen := 0
		bestDist := 0
		if pos+minMatch <= len(src) {
			h := hash3(src, pos)
			cand := head[h]
			prev[pos] = cand
			head[h] = pos

			steps := 0
			for cand >= 0 && pos-cand <= windowSize && steps < maxChain {
				steps++
				maxL := len(src) - pos
				if maxL > maxMatch {
					maxL = maxMatch
				}
				l := 0
				for l < maxL && src[cand+l] == src[pos+l] {
					l++
				}
				if l >= minMatch && l > bestLen {
					bestLen = l
					bestDist = pos - cand
					if l == maxMatch {
						break
					}
				}
				cand = prev[cand]
			}
		}

		if bestLen >= minMatch {
			tokens = append(tokens, token{isMatch: true, dist: uint16(bestDist), length: uint16(bestLen)})
			// Insert skipped positions into hash chain for better compression
			for i := 1; i < bestLen && pos+i+minMatch <= len(src); i++ {
				h := hash3(src, pos+i)
				prev[pos+i] = head[h]
				head[h] = pos + i
			}
			pos += bestLen
		} else {
			tokens = append(tokens, token{isMatch: false, lit: src[pos]})
			pos++
		}
	}

	// Pack tokens in groups of 8 with a 1-byte bitmask header
	for i := 0; i < len(tokens); i += 8 {
		end := i + 8
		if end > len(tokens) {
			end = len(tokens)
		}
		var flags byte
		var block bytes.Buffer
		for j := i; j < end; j++ {
			t := tokens[j]
			if t.isMatch {
				flags |= 1 << uint(j-i)
				var d [2]byte
				binary.LittleEndian.PutUint16(d[:], t.dist)
				block.Write(d[:])
				block.WriteByte(byte(t.length - minMatch))
			} else {
				block.WriteByte(t.lit)
			}
		}
		out.WriteByte(flags)
		out.Write(block.Bytes())
	}
	return out.Bytes()
}

func Decompress(data []byte) ([]byte, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("truncated header")
	}
	origLen := int(binary.LittleEndian.Uint32(data[:4]))
	out := make([]byte, 0, origLen)
	pos := 4

	for len(out) < origLen {
		if pos >= len(data) {
			return nil, fmt.Errorf("unexpected eof at flag")
		}
		flags := data[pos]
		pos++
		for bit := 0; bit < 8 && len(out) < origLen; bit++ {
			if (flags & (1 << uint(bit))) != 0 {
				if pos+3 > len(data) {
					return nil, fmt.Errorf("truncated match")
				}
				dist := int(binary.LittleEndian.Uint16(data[pos : pos+2]))
				length := int(data[pos+2]) + minMatch
				pos += 3
				if dist == 0 || dist > len(out) {
					return nil, fmt.Errorf("invalid match distance %d at out len %d", dist, len(out))
				}
				start := len(out) - dist
				for k := 0; k < length; k++ {
					out = append(out, out[start+k])
				}
			} else {
				if pos >= len(data) {
					return nil, fmt.Errorf("truncated literal")
				}
				out = append(out, data[pos])
				pos++
			}
		}
	}
	return out, nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// 1. Repetitive text should compress strongly
	var text bytes.Buffer
	for i := 0; i < 80; i++ {
		_, _ = fmt.Fprintf(&text, "event=%03d status=OK message=the quick brown fox jumps over the lazy dog\n", i%10)
	}
	comp := Compress(text.Bytes())
	assert(len(comp) < text.Len()/3, "compression ratio on repetitive text")
	dec, err := Decompress(comp)
	assert(err == nil && bytes.Equal(dec, text.Bytes()), "repetitive round-trip")

	// 2. Overlapping RLE-like match (dist < length)
	rle := bytes.Repeat([]byte("ABC"), 500)
	compRLE := Compress(rle)
	assert(len(compRLE) < 100, "overlapping match compression")
	decRLE, err := Decompress(compRLE)
	assert(err == nil && bytes.Equal(decRLE, rle), "overlapping round-trip")

	// 3. Edge cases: empty, 1-byte, pseudo-random
	for _, sample := range [][]byte{{}, {0x42}, []byte("ab"), func() []byte {
		b := make([]byte, 2048)
		x := uint32(123456789)
		for i := range b {
			x ^= x << 13
			x ^= x >> 17
			x ^= x << 5
			b[i] = byte(x)
		}
		return b
	}()} {
		c := Compress(sample)
		d, err := Decompress(c)
		assert(err == nil && bytes.Equal(d, sample), "edge case round-trip")
	}

	fmt.Println("OK: projects/p072_lz77_codec")
}
