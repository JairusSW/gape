package main

import (
	"bytes"
	"fmt"
)

const (
	clearCode = 256
	eoiCode   = 257
	firstCode = 258
	maxWidth  = 12
	maxCodes  = 1 << maxWidth
)

type bitWriter struct {
	buf   bytes.Buffer
	acc   uint32
	nbits uint8
}

func (bw *bitWriter) write(code uint16, width uint8) {
	bw.acc |= uint32(code) << bw.nbits
	bw.nbits += width
	for bw.nbits >= 8 {
		bw.buf.WriteByte(byte(bw.acc))
		bw.acc >>= 8
		bw.nbits -= 8
	}
}

func (bw *bitWriter) flush() []byte {
	if bw.nbits > 0 {
		bw.buf.WriteByte(byte(bw.acc))
		bw.acc = 0
		bw.nbits = 0
	}
	return bw.buf.Bytes()
}

type bitReader struct {
	data  []byte
	pos   int
	acc   uint32
	nbits uint8
}

func (br *bitReader) read(width uint8) (uint16, error) {
	for br.nbits < width {
		if br.pos >= len(br.data) {
			return 0, fmt.Errorf("unexpected eof")
		}
		br.acc |= uint32(br.data[br.pos]) << br.nbits
		br.pos++
		br.nbits += 8
	}
	mask := uint32((1 << width) - 1)
	code := uint16(br.acc & mask)
	br.acc >>= width
	br.nbits -= width
	return code, nil
}

func Compress(src []byte) ([]byte, int) {
	var bw bitWriter
	dict := make(map[string]uint16, maxCodes)
	nextCode := uint16(firstCode)
	width := uint8(9)
	resets := 0

	reset := func() {
		clear(dict)
		nextCode = firstCode
		width = 9
	}

	bw.write(clearCode, width)
	if len(src) == 0 {
		bw.write(eoiCode, width)
		return bw.flush(), resets
	}

	w := string(src[0:1])
	for i := 1; i < len(src); i++ {
		c := src[i]
		wc := w + string(c)
		if _, ok := dict[wc]; ok {
			w = wc
			continue
		}
		if len(w) == 1 {
			bw.write(uint16(w[0]), width)
		} else {
			bw.write(dict[w], width)
		}

		if nextCode < maxCodes {
			dict[wc] = nextCode
			nextCode++
			if nextCode > (1<<width) && width < maxWidth {
				width++
			}
		} else {
			bw.write(clearCode, width)
			reset()
			resets++
		}
		w = string(c)
	}

	if len(w) == 1 {
		bw.write(uint16(w[0]), width)
	} else {
		bw.write(dict[w], width)
	}
	bw.write(eoiCode, width)
	return bw.flush(), resets
}

func Decompress(data []byte) ([]byte, error) {
	br := &bitReader{data: data}
	var table [maxCodes][]byte
	for i := 0; i < 256; i++ {
		table[i] = []byte{byte(i)}
	}
	nextCode := uint16(firstCode)
	width := uint8(9)

	var out bytes.Buffer
	var prev []byte

	for {
		code, err := br.read(width)
		if err != nil {
			return nil, err
		}
		if code == eoiCode {
			break
		}
		if code == clearCode {
			nextCode = firstCode
			width = 9
			prev = nil
			continue
		}

		var entry []byte
		if code < nextCode {
			entry = table[code]
		} else if code == nextCode && len(prev) > 0 {
			// Classic KwKwK LZW special case
			entry = append(append([]byte(nil), prev...), prev[0])
		} else {
			return nil, fmt.Errorf("invalid LZW code %d (next=%d)", code, nextCode)
		}

		out.Write(entry)
		if len(prev) > 0 && nextCode < maxCodes {
			newEntry := make([]byte, len(prev)+1)
			copy(newEntry, prev)
			newEntry[len(prev)] = entry[0]
			table[nextCode] = newEntry
			nextCode++
			if nextCode >= (1<<width) && width < maxWidth {
				width++
			}
		}
		prev = entry
	}
	return out.Bytes(), nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// 1. Repetitive text compresses strongly
	rep := bytes.Repeat([]byte("TOBEORNOTTOBEORTOBEORNOT#"), 80)
	comp, _ := Compress(rep)
	assert(len(comp) < len(rep)/4, "repetitive LZW compression")
	dec, err := Decompress(comp)
	assert(err == nil && bytes.Equal(dec, rep), "repetitive round-trip")

	// 2. KwKwK edge case trigger ("ABABABABAB...")
	kwk := bytes.Repeat([]byte("AB"), 500)
	compK, _ := Compress(kwk)
	decK, err := Decompress(compK)
	assert(err == nil && bytes.Equal(decK, kwk), "KwKwK round-trip")

	// 3. Large high-entropy stream to force multiple dictionary resets (>4096 phrases)
	big := make([]byte, 16000)
	x := uint32(987654321)
	for i := range big {
		x ^= x << 13
		x ^= x >> 17
		x ^= x << 5
		big[i] = byte(x % 64)
	}
	compBig, resets := Compress(big)
	assert(resets >= 2, fmt.Sprintf("expected >=2 dictionary resets, got %d", resets))
	decBig, err := Decompress(compBig)
	assert(err == nil && bytes.Equal(decBig, big), "reset stream round-trip")

	// 4. Empty & 1-byte
	for _, sample := range [][]byte{{}, {0x7F}} {
		c, _ := Compress(sample)
		d, err := Decompress(c)
		assert(err == nil && bytes.Equal(d, sample), "edge case round-trip")
	}

	fmt.Println("OK: projects/p076_lzw_codec")
}
