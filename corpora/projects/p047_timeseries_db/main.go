package main

import (
	"fmt"
	"math"
	"math/bits"
)

// Bit-level writer/reader for Gorilla-style time-series compression.
type bitWriter struct {
	buf  []byte
	cur  byte
	nbits uint8
}

func (bw *bitWriter) writeBit(b uint8) {
	bw.cur = (bw.cur << 1) | (b & 1)
	bw.nbits++
	if bw.nbits == 8 {
		bw.buf = append(bw.buf, bw.cur)
		bw.cur = 0
		bw.nbits = 0
	}
}

func (bw *bitWriter) writeBits(v uint64, n int) {
	for i := n - 1; i >= 0; i-- {
		bw.writeBit(uint8((v >> i) & 1))
	}
}

func (bw *bitWriter) bytes() []byte {
	out := append([]byte(nil), bw.buf...)
	if bw.nbits > 0 {
		out = append(out, bw.cur<<(8-bw.nbits))
	}
	return out
}

type bitReader struct {
	buf    []byte
	bitPos int
}

func (br *bitReader) readBit() uint8 {
	b := (br.buf[br.bitPos/8] >> (7 - uint(br.bitPos%8))) & 1
	br.bitPos++
	return b
}

func (br *bitReader) readBits(n int) uint64 {
	var v uint64
	for i := 0; i < n; i++ {
		v = (v << 1) | uint64(br.readBit())
	}
	return v
}

type tsPoint struct {
	ts  int64
	val float64
}

type gorillaChunk struct {
	count      int
	bw         bitWriter
	t0, tPrev  int64
	prevDelta  int64
	prevVal    uint64
	prevLead   int
	prevTrail  int
}

func newGorillaChunk() *gorillaChunk {
	return &gorillaChunk{prevLead: -1}
}

func (g *gorillaChunk) Append(ts int64, val float64) {
	vb := math.Float64bits(val)
	if g.count == 0 {
		g.t0 = ts
		g.tPrev = ts
		g.prevVal = vb
		g.bw.writeBits(uint64(ts), 64)
		g.bw.writeBits(vb, 64)
		g.count++
		return
	}
	delta := ts - g.tPrev
	if g.count == 1 {
		g.bw.writeBits(uint64(delta), 32)
		g.prevDelta = delta
	} else {
		dod := delta - g.prevDelta
		switch {
		case dod == 0:
			g.bw.writeBit(0)
		case dod >= -63 && dod <= 64:
			g.bw.writeBits(0b10, 2)
			g.bw.writeBits(uint64(dod+63), 7)
		case dod >= -255 && dod <= 256:
			g.bw.writeBits(0b110, 3)
			g.bw.writeBits(uint64(dod+255), 9)
		default:
			g.bw.writeBits(0b111, 3)
			g.bw.writeBits(uint64(dod), 64)
		}
		g.prevDelta = delta
	}
	g.tPrev = ts

	// Gorilla XOR float compression
	xor := vb ^ g.prevVal
	if xor == 0 {
		g.bw.writeBit(0)
	} else {
		g.bw.writeBit(1)
		lead := bits.LeadingZeros64(xor)
		trail := bits.TrailingZeros64(xor)
		if lead > 31 {
			lead = 31
		}
		if g.prevLead != -1 && lead >= g.prevLead && trail >= g.prevTrail {
			g.bw.writeBit(0)
			sigBits := 64 - g.prevLead - g.prevTrail
			g.bw.writeBits(xor>>uint(g.prevTrail), sigBits)
		} else {
			g.bw.writeBit(1)
			sigBits := 64 - lead - trail
			g.bw.writeBits(uint64(lead), 5)
			g.bw.writeBits(uint64(sigBits-1), 6)
			g.bw.writeBits(xor>>uint(trail), sigBits)
			g.prevLead = lead
			g.prevTrail = trail
		}
	}
	g.prevVal = vb
	g.count++
}

func (g *gorillaChunk) Decode() []tsPoint {
	if g.count == 0 {
		return nil
	}
	br := &bitReader{buf: g.bw.bytes()}
	out := make([]tsPoint, 0, g.count)
	tPrev := int64(br.readBits(64))
	vPrev := br.readBits(64)
	out = append(out, tsPoint{ts: tPrev, val: math.Float64frombits(vPrev)})

	var prevDelta int64
	prevLead, prevTrail := 0, 0
	for i := 1; i < g.count; i++ {
		var delta int64
		if i == 1 {
			delta = int64(int32(br.readBits(32)))
		} else {
			var dod int64
			if br.readBit() == 0 {
				dod = 0
			} else if br.readBit() == 0 {
				dod = int64(br.readBits(7)) - 63
			} else if br.readBit() == 0 {
				dod = int64(br.readBits(9)) - 255
			} else {
				dod = int64(br.readBits(64))
			}
			delta = prevDelta + dod
		}
		prevDelta = delta
		tPrev += delta

		if br.readBit() == 1 {
			if br.readBit() == 1 {
				prevLead = int(br.readBits(5))
				sigBits := int(br.readBits(6)) + 1
				prevTrail = 64 - prevLead - sigBits
			}
			sigBits := 64 - prevLead - prevTrail
			xor := br.readBits(sigBits) << uint(prevTrail)
			vPrev ^= xor
		}
		out = append(out, tsPoint{ts: tPrev, val: math.Float64frombits(vPrev)})
	}
	return out
}

type bucketAgg struct {
	bucketStart int64
	avg         float64
	min         float64
	max         float64
	count       int
}

func downsample(pts []tsPoint, bucketSec int64) []bucketAgg {
	var out []bucketAgg
	for _, p := range pts {
		bStart := (p.ts / bucketSec) * bucketSec
		if len(out) == 0 || out[len(out)-1].bucketStart != bStart {
			out = append(out, bucketAgg{bucketStart: bStart, avg: p.val, min: p.val, max: p.val, count: 1})
			continue
		}
		cur := &out[len(out)-1]
		cur.avg += p.val
		if p.val < cur.min {
			cur.min = p.val
		}
		if p.val > cur.max {
			cur.max = p.val
		}
		cur.count++
	}
	for i := range out {
		out[i].avg /= float64(out[i].count)
	}
	return out
}

func main() {
	chunk := newGorillaChunk()
	const N = 300
	orig := make([]tsPoint, 0, N)
	baseTS := int64(1700000000)
	for i := 0; i < N; i++ {
		// Regular 10s interval with occasional 1s jitter.
		jitter := int64(0)
		if i%25 == 0 {
			jitter = 1
		}
		ts := baseTS + int64(i)*10 + jitter
		// Slowly varying temperature metric (high XOR compressibility).
		val := 22.5 + math.Round(math.Sin(float64(i)/20.0)*4.0)/4.0
		chunk.Append(ts, val)
		orig = append(orig, tsPoint{ts: ts, val: val})
	}

	rawBytes := N * 16 // 8 bytes ts + 8 bytes float64
	compBytes := len(chunk.bw.bytes())
	if compBytes >= rawBytes/2 {
		panic(fmt.Sprintf("poor compression: %d bytes vs %d raw", compBytes, rawBytes))
	}

	decoded := chunk.Decode()
	if len(decoded) != len(orig) {
		panic("decoded length mismatch")
	}
	for i := range orig {
		if decoded[i].ts != orig[i].ts || math.Float64bits(decoded[i].val) != math.Float64bits(orig[i].val) {
			panic(fmt.Sprintf("mismatch at %d: got %+v want %+v", i, decoded[i], orig[i]))
		}
	}

	// Downsample into 60-second buckets.
	buckets := downsample(decoded, 60)
	if len(buckets) < 40 || len(buckets) > 60 {
		panic(fmt.Sprintf("unexpected bucket count: %d", len(buckets)))
	}
	totalPts := 0
	for _, b := range buckets {
		if b.min > b.avg || b.avg > b.max {
			panic("invalid bucket min/avg/max")
		}
		totalPts += b.count
	}
	if totalPts != N {
		panic("downsampled point count mismatch")
	}

	fmt.Println("OK: projects/p047_timeseries_db")
}
