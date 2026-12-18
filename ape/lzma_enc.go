// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 Jairus Tanaka <me@jairus.dev>

package ape

import (
	"encoding/binary"
	"errors"
	"math"
	"math/bits"
)

const (
	lzmaProbInit   = 1024
	lzmaTopValue   = 0x01000000
	lzmaNumStates  = 12
	lzmaLC         = 3
	lzmaLP         = 0
	lzmaPB         = 2
	lzmaPropByte   = (lzmaPB*5+lzmaLP)*9 + lzmaLC // 0x5D
	lzmaPBMask     = (1 << lzmaPB) - 1
	lzmaMaxMatch   = 273
	lzmaPriceShift = 4 // 16 units per bit
)

var lzmaProbPrices [128]uint32

func init() {
	for i := 0; i < 128; i++ {
		p := float64(i*16+8) / 2048.0
		lzmaProbPrices[i] = uint32(math.Round(-math.Log2(p) * float64(1<<lzmaPriceShift)))
	}
}

func lzmaPrice0(prob uint16) uint32 {
	return lzmaProbPrices[prob>>4]
}

func lzmaPrice1(prob uint16) uint32 {
	return lzmaProbPrices[(2048-prob)>>4]
}

func lzmaPriceBit(prob uint16, bit uint32) uint32 {
	if bit == 0 {
		return lzmaProbPrices[prob>>4]
	}
	return lzmaProbPrices[(2048-prob)>>4]
}

type lzmaRangeEnc struct {
	buf       []byte
	low       uint64
	range_    uint32
	cacheSize uint64
	cache     byte
}

func (r *lzmaRangeEnc) init(capHint int) {
	r.buf = make([]byte, 0, capHint)
	r.low = 0
	r.range_ = 0xFFFFFFFF
	r.cacheSize = 1
	r.cache = 0
}

func (r *lzmaRangeEnc) shiftLow() {
	lowHi := uint32(r.low >> 32)
	if lowHi != 0 || uint32(r.low) < 0xFF000000 {
		temp := r.cache
		for {
			r.buf = append(r.buf, byte(uint32(temp)+lowHi))
			temp = 0xFF
			r.cacheSize--
			if r.cacheSize == 0 {
				break
			}
		}
		r.cache = byte(r.low >> 24)
	}
	r.cacheSize++
	r.low = uint64(uint32(r.low) << 8)
}

func (r *lzmaRangeEnc) encodeBit(prob *uint16, bit uint32) {
	p := uint32(*prob)
	bound := (r.range_ >> 11) * p
	if bit == 0 {
		r.range_ = bound
		*prob = uint16(p + ((2048 - p) >> 5))
	} else {
		r.low += uint64(bound)
		r.range_ -= bound
		*prob = uint16(p - (p >> 5))
	}
	if r.range_ < lzmaTopValue {
		r.range_ <<= 8
		r.shiftLow()
	}
}

func (r *lzmaRangeEnc) encodeDirect(val uint32, numBits int) {
	for i := numBits - 1; i >= 0; i-- {
		r.range_ >>= 1
		if (val>>uint(i))&1 != 0 {
			r.low += uint64(r.range_)
		}
		if r.range_ < lzmaTopValue {
			r.range_ <<= 8
			r.shiftLow()
		}
	}
}

func (r *lzmaRangeEnc) encodeTree(probs []uint16, bits int, sym uint32) {
	m := uint32(1)
	for i := bits - 1; i >= 0; i-- {
		bit := (sym >> uint(i)) & 1
		r.encodeBit(&probs[m], bit)
		m = (m << 1) | bit
	}
}

func (r *lzmaRangeEnc) encodeRevTree(probs []uint16, bits int, sym uint32) {
	m := uint32(1)
	for i := 0; i < bits; i++ {
		bit := sym & 1
		r.encodeBit(&probs[m], bit)
		m = (m << 1) | bit
		sym >>= 1
	}
}

func (r *lzmaRangeEnc) flush() {
	for i := 0; i < 5; i++ {
		r.shiftLow()
	}
}

type lzmaLenModel struct {
	choice   uint16
	choice2  uint16
	low      [4][8]uint16
	mid      [4][8]uint16
	high     [256]uint16
	prices   [4][lzmaMaxMatch + 1]uint32
	counters [4]uint32
}

func (lm *lzmaLenModel) init() {
	lm.choice = lzmaProbInit
	lm.choice2 = lzmaProbInit
	for i := range lm.low {
		for j := range lm.low[i] {
			lm.low[i][j] = lzmaProbInit
			lm.mid[i][j] = lzmaProbInit
		}
	}
	for i := range lm.high {
		lm.high[i] = lzmaProbInit
	}
	for ps := uint32(0); ps < 4; ps++ {
		lm.updateTable(ps)
	}
}

func (lm *lzmaLenModel) updateTable(posState uint32) {
	a0 := lzmaPrice0(lm.choice)
	a1 := lzmaPrice1(lm.choice)
	b0 := a1 + lzmaPrice0(lm.choice2)
	b1 := a1 + lzmaPrice1(lm.choice2)
	p := &lm.prices[posState]
	for i := uint32(0); i < 8; i++ {
		p[i+2] = a0 + treePrice(lm.low[posState][:], 3, i)
	}
	for i := uint32(0); i < 8; i++ {
		p[i+10] = b0 + treePrice(lm.mid[posState][:], 3, i)
	}
	for i := uint32(0); i < lzmaMaxMatch-17; i++ {
		p[i+18] = b1 + treePrice(lm.high[:], 8, i)
	}
	lm.counters[posState] = 8
}

func (lm *lzmaLenModel) encode(rc *lzmaRangeEnc, length uint32, posState uint32) {
	l := length - 2
	if l < 8 {
		rc.encodeBit(&lm.choice, 0)
		rc.encodeTree(lm.low[posState][:], 3, l)
	} else if l < 16 {
		rc.encodeBit(&lm.choice, 1)
		rc.encodeBit(&lm.choice2, 0)
		rc.encodeTree(lm.mid[posState][:], 3, l-8)
	} else {
		rc.encodeBit(&lm.choice, 1)
		rc.encodeBit(&lm.choice2, 1)
		rc.encodeTree(lm.high[:], 8, l-16)
	}
	lm.counters[posState]--
	if lm.counters[posState] == 0 {
		lm.updateTable(posState)
	}
}

func (lm *lzmaLenModel) price(length uint32, posState uint32) uint32 {
	return lm.prices[posState][length]
}

func treePrice(probs []uint16, bits int, sym uint32) uint32 {
	var price uint32
	m := uint32(1)
	for i := bits - 1; i >= 0; i-- {
		bit := (sym >> uint(i)) & 1
		price += lzmaPriceBit(probs[m], bit)
		m = (m << 1) | bit
	}
	return price
}

func revTreePrice(probs []uint16, bits int, sym uint32) uint32 {
	var price uint32
	m := uint32(1)
	for i := 0; i < bits; i++ {
		bit := sym & 1
		price += lzmaPriceBit(probs[m], bit)
		m = (m << 1) | bit
		sym >>= 1
	}
	return price
}

func lzmaPosSlot(dist uint32) uint32 {
	if dist < 4 {
		return dist
	}
	n := uint32(bits.Len32(dist) - 1)
	return (n << 1) + ((dist >> (n - 1)) & 1)
}

type lzmaModel struct {
	isMatch       [lzmaNumStates][4]uint16
	isRep         [lzmaNumStates]uint16
	isRepG0       [lzmaNumStates]uint16
	isRepG1       [lzmaNumStates]uint16
	isRepG2       [lzmaNumStates]uint16
	isRep0Long    [lzmaNumStates][4]uint16
	posSlot       [4][64]uint16
	specPos       [128]uint16
	align         [16]uint16
	matchLen      lzmaLenModel
	repLen        lzmaLenModel
	litProbs      [768 << lzmaLC]uint16
	posSlotPrices [4][64]uint32
	distPrices    [4][128]uint32
	alignPrices   [16]uint32
	distPriceCnt  uint32
	alignPriceCnt uint32
}

func (m *lzmaModel) init() {
	for i := range m.isMatch {
		for j := range m.isMatch[i] {
			m.isMatch[i][j] = lzmaProbInit
			m.isRep0Long[i][j] = lzmaProbInit
		}
		m.isRep[i] = lzmaProbInit
		m.isRepG0[i] = lzmaProbInit
		m.isRepG1[i] = lzmaProbInit
		m.isRepG2[i] = lzmaProbInit
	}
	for i := range m.posSlot {
		for j := range m.posSlot[i] {
			m.posSlot[i][j] = lzmaProbInit
		}
	}
	for i := range m.specPos {
		m.specPos[i] = lzmaProbInit
	}
	for i := range m.align {
		m.align[i] = lzmaProbInit
	}
	m.matchLen.init()
	m.repLen.init()
	for i := range m.litProbs {
		m.litProbs[i] = lzmaProbInit
	}
	m.updateDistPrices()
	m.updateAlignPrices()
}

func (m *lzmaModel) updateAlignPrices() {
	for i := uint32(0); i < 16; i++ {
		m.alignPrices[i] = revTreePrice(m.align[:], 4, i)
	}
	m.alignPriceCnt = 8
}

func (m *lzmaModel) updateDistPrices() {
	var temp [128]uint32
	for dist := uint32(4); dist < 128; dist++ {
		slot := lzmaPosSlot(dist)
		numBits := int((slot >> 1) - 1)
		base := (2 | (slot & 1)) << uint(numBits)
		temp[dist] = revTreePrice(m.specPos[base-slot:], numBits, dist-base)
	}
	for ls := 0; ls < 4; ls++ {
		for slot := uint32(0); slot < 64; slot++ {
			p := treePrice(m.posSlot[ls][:], 6, slot)
			if slot >= 14 {
				p += ((slot >> 1) - 5) << lzmaPriceShift
			}
			m.posSlotPrices[ls][slot] = p
		}
		for dist := uint32(0); dist < 4; dist++ {
			m.distPrices[ls][dist] = m.posSlotPrices[ls][dist]
		}
		for dist := uint32(4); dist < 128; dist++ {
			slot := lzmaPosSlot(dist)
			m.distPrices[ls][dist] = m.posSlotPrices[ls][slot] + temp[dist]
		}
	}
	m.distPriceCnt = 16
}

func (m *lzmaModel) literalPrice(state uint32, prevByte, curByte, matchByte byte) uint32 {
	probs := m.litProbs[768*(uint32(prevByte)>>(8-lzmaLC)):]
	var price uint32
	sym := uint32(1)
	if state >= 7 {
		mb := uint32(matchByte)
		for i := 7; i >= 0; i-- {
			mbit := (mb >> uint(i)) & 1
			bit := (uint32(curByte) >> uint(i)) & 1
			price += lzmaPriceBit(probs[((1+mbit)<<8)+sym], bit)
			sym = (sym << 1) | bit
			if mbit != bit {
				for j := i - 1; j >= 0; j-- {
					b2 := (uint32(curByte) >> uint(j)) & 1
					price += lzmaPriceBit(probs[sym], b2)
					sym = (sym << 1) | b2
				}
				return price
			}
		}
		return price
	}
	for i := 7; i >= 0; i-- {
		bit := (uint32(curByte) >> uint(i)) & 1
		price += lzmaPriceBit(probs[sym], bit)
		sym = (sym << 1) | bit
	}
	return price
}

func (m *lzmaModel) encodeLiteral(rc *lzmaRangeEnc, state uint32, prevByte, curByte, matchByte byte) {
	probs := m.litProbs[768*(uint32(prevByte)>>(8-lzmaLC)):]
	sym := uint32(1)
	if state >= 7 {
		mb := uint32(matchByte)
		for i := 7; i >= 0; i-- {
			mbit := (mb >> uint(i)) & 1
			bit := (uint32(curByte) >> uint(i)) & 1
			rc.encodeBit(&probs[((1+mbit)<<8)+sym], bit)
			sym = (sym << 1) | bit
			if mbit != bit {
				for j := i - 1; j >= 0; j-- {
					b2 := (uint32(curByte) >> uint(j)) & 1
					rc.encodeBit(&probs[sym], b2)
					sym = (sym << 1) | b2
				}
				return
			}
		}
		return
	}
	for i := 7; i >= 0; i-- {
		bit := (uint32(curByte) >> uint(i)) & 1
		rc.encodeBit(&probs[sym], bit)
		sym = (sym << 1) | bit
	}
}

func (m *lzmaModel) distPrice(dist uint32, length uint32) uint32 {
	lenState := length - 2
	if lenState > 3 {
		lenState = 3
	}
	if dist < 128 {
		return m.distPrices[lenState][dist]
	}
	return m.posSlotPrices[lenState][lzmaPosSlot(dist)] + m.alignPrices[dist&15]
}

func (m *lzmaModel) encodeDist(rc *lzmaRangeEnc, dist uint32, length uint32) {
	lenState := length - 2
	if lenState > 3 {
		lenState = 3
	}
	slot := lzmaPosSlot(dist)
	rc.encodeTree(m.posSlot[lenState][:], 6, slot)
	if slot >= 4 {
		numBits := int((slot >> 1) - 1)
		base := (2 | (slot & 1)) << uint(numBits)
		rem := dist - base
		if slot < 14 {
			rc.encodeRevTree(m.specPos[base-slot:], numBits, rem)
		} else {
			rc.encodeDirect(rem>>4, numBits-4)
			rc.encodeRevTree(m.align[:], 4, rem&15)
			m.alignPriceCnt--
			if m.alignPriceCnt == 0 {
				m.updateAlignPrices()
			}
		}
	}
	m.distPriceCnt--
	if m.distPriceCnt == 0 {
		m.updateDistPrices()
	}
}

func (m *lzmaModel) repHeaderPrice(repIdx int, state uint32, posState uint32) uint32 {
	p := lzmaPrice1(m.isMatch[state][posState]) + lzmaPrice1(m.isRep[state])
	switch repIdx {
	case 0:
		return p + lzmaPrice0(m.isRepG0[state]) + lzmaPrice1(m.isRep0Long[state][posState])
	case 1:
		return p + lzmaPrice1(m.isRepG0[state]) + lzmaPrice0(m.isRepG1[state])
	case 2:
		return p + lzmaPrice1(m.isRepG0[state]) + lzmaPrice1(m.isRepG1[state]) + lzmaPrice0(m.isRepG2[state])
	default:
		return p + lzmaPrice1(m.isRepG0[state]) + lzmaPrice1(m.isRepG1[state]) + lzmaPrice1(m.isRepG2[state])
	}
}

func (m *lzmaModel) shortRep0Price(state uint32, posState uint32) uint32 {
	return lzmaPrice1(m.isMatch[state][posState]) + lzmaPrice1(m.isRep[state]) +
		lzmaPrice0(m.isRepG0[state]) + lzmaPrice0(m.isRep0Long[state][posState])
}

func commonMatchLen(src []byte, a, b, limit int) int {
	n := 0
	for n+8 <= limit && binary.LittleEndian.Uint64(src[a+n:]) == binary.LittleEndian.Uint64(src[b+n:]) {
		n += 8
	}
	for n < limit && src[a+n] == src[b+n] {
		n++
	}
	return n
}

func hash2(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8
}

func hash3(b []byte) uint32 {
	v := uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16
	return (v * 0x1e35a7bd) >> 16
}

func hash4(b []byte) uint32 {
	v := binary.LittleEndian.Uint32(b)
	return (v * 0x9e3779b1) >> 12 // 20-bit (1M buckets)
}

const (
	optBackLit  = 0xFFFFFFFF
	optInfPrice = 0x3FFFFFFF
	optBufSize  = 1024
)

type lzmaMatch struct {
	length uint16
	dist   uint32 // 0-based distance
}

type lzmaOptNode struct {
	price       uint32
	posPrev     uint16
	backPrev    uint32 // optBackLit, 0..3 = rep0..rep3, 4+dist = normal match
	prev1IsChar bool
	prev2       bool
	posPrev2    uint16
	backPrev2   uint32
	state       uint32
	reps        [4]uint32
}

func nextStateLit(s uint32) uint32 {
	if s < 4 {
		return 0
	}
	if s < 10 {
		return s - 3
	}
	return s - 6
}

func nextStateMatch(s uint32) uint32 {
	if s < 7 {
		return 7
	}
	return 10
}

func nextStateRep(s uint32) uint32 {
	if s < 7 {
		return 8
	}
	return 11
}

func nextStateShortRep(s uint32) uint32 {
	if s < 7 {
		return 9
	}
	return 11
}

// lzma1EncodeRawFast encodes src into a raw LZMA1 stream (lc=3, lp=0, pb=2 -> prop 0x5D)
// using Igor Pavlov's forward dynamic-programming optimal parser over a 1024-byte window
// backed by a fast hc2+hc3+hc4 hash-chain match finder.
func lzma1EncodeRawFast(src []byte) ([]byte, byte, error) {
	n := len(src)
	if n == 0 {
		return nil, lzmaPropByte, errors.New("lzma: empty input")
	}

	var model lzmaModel
	model.init()
	var rc lzmaRangeEnc
	rc.init(n/2 + 64)

	const (
		hash4Size = 1 << 20
		hash3Size = 1 << 16
		hash2Size = 1 << 16
		maxChain  = 96
		niceLen   = 128
	)
	h4 := make([]int32, hash4Size)
	h3a := make([]int32, hash3Size)
	h3b := make([]int32, hash3Size)
	h2 := make([]int32, hash2Size)
	prev := make([]int32, n)
	for i := range h4 {
		h4[i] = -1
	}
	for i := range h3a {
		h3a[i] = -1
		h3b[i] = -1
	}
	for i := range h2 {
		h2[i] = -1
	}

	insertPos := func(p int) {
		if p+2 <= n {
			h2[hash2(src[p:])] = int32(p)
		}
		if p+3 <= n {
			k3 := hash3(src[p:])
			h3b[k3] = h3a[k3]
			h3a[k3] = int32(p)
		}
		if p+4 <= n {
			k := hash4(src[p:])
			prev[p] = h4[k]
			h4[k] = int32(p)
		} else {
			prev[p] = -1
		}
	}

	// Collect strictly-increasing-length normal matches at pos (closest distance for each length).
	var matchBuf [128]lzmaMatch
	findMatches := func(pos int) []lzmaMatch {
		rem := n - pos
		if rem > lzmaMaxMatch {
			rem = lzmaMaxMatch
		}
		if rem < 2 {
			return nil
		}
		cnt := 0
		maxLen := 1

		// 2-byte close match (distance < 4096)
		if p2 := int(h2[hash2(src[pos:])]); p2 >= 0 && p2 < pos {
			dist := uint32(pos - p2 - 1)
			if dist < 4096 && src[p2] == src[pos] && src[p2+1] == src[pos+1] {
				ml := 2 + commonMatchLen(src, p2+2, pos+2, rem-2)
				matchBuf[cnt] = lzmaMatch{length: uint16(ml), dist: dist}
				cnt++
				maxLen = ml
			}
		}
		if rem < 3 {
			return matchBuf[:cnt]
		}

		// 3-byte close matches (2-way table, distance < 65536)
		k3 := hash3(src[pos:])
		for _, p3 := range [2]int{int(h3a[k3]), int(h3b[k3])} {
			if p3 >= 0 && p3 < pos {
				dist := uint32(pos - p3 - 1)
				if dist < 65536 && src[p3] == src[pos] && src[p3+1] == src[pos+1] && src[p3+2] == src[pos+2] {
					ml := 3 + commonMatchLen(src, p3+3, pos+3, rem-3)
					if ml > maxLen {
						matchBuf[cnt] = lzmaMatch{length: uint16(ml), dist: dist}
						cnt++
						maxLen = ml
					}
				}
			}
		}
		if rem < 4 || maxLen >= niceLen {
			return matchBuf[:cnt]
		}

		// 4-byte hash chain walk
		w0 := binary.LittleEndian.Uint32(src[pos:])
		cur := int(h4[hash4(src[pos:])])
		for steps := 0; cur >= 0 && steps < maxChain; steps++ {
			if cur < pos {
				if (maxLen >= rem || src[cur+maxLen] == src[pos+maxLen]) &&
					binary.LittleEndian.Uint32(src[cur:]) == w0 {
					ml := 4 + commonMatchLen(src, cur+4, pos+4, rem-4)
					if ml > maxLen {
						dist := uint32(pos - cur - 1)
						if cnt < len(matchBuf) {
							matchBuf[cnt] = lzmaMatch{length: uint16(ml), dist: dist}
							cnt++
						}
						maxLen = ml
						if ml >= niceLen {
							break
						}
					}
				}
			}
			cur = int(prev[cur])
		}
		return matchBuf[:cnt]
	}

	var state uint32
	reps := [4]uint32{1, 1, 1, 1}
	pos := 0

	emitOp := func(p int, length uint32, back uint32) {
		posState := uint32(p) & lzmaPBMask
		if back == optBackLit {
			rc.encodeBit(&model.isMatch[state][posState], 0)
			var prevB, matchB byte
			if p > 0 {
				prevB = src[p-1]
			}
			if int(reps[0]) <= p {
				matchB = src[p-int(reps[0])]
			}
			model.encodeLiteral(&rc, state, prevB, src[p], matchB)
			state = nextStateLit(state)
			return
		}
		rc.encodeBit(&model.isMatch[state][posState], 1)
		if back < 4 {
			rc.encodeBit(&model.isRep[state], 1)
			switch back {
			case 0:
				rc.encodeBit(&model.isRepG0[state], 0)
				if length == 1 {
					rc.encodeBit(&model.isRep0Long[state][posState], 0)
					state = nextStateShortRep(state)
					return
				}
				rc.encodeBit(&model.isRep0Long[state][posState], 1)
			case 1:
				rc.encodeBit(&model.isRepG0[state], 1)
				rc.encodeBit(&model.isRepG1[state], 0)
				reps[0], reps[1] = reps[1], reps[0]
			case 2:
				rc.encodeBit(&model.isRepG0[state], 1)
				rc.encodeBit(&model.isRepG1[state], 1)
				rc.encodeBit(&model.isRepG2[state], 0)
				d := reps[2]
				reps[2], reps[1], reps[0] = reps[1], reps[0], d
			case 3:
				rc.encodeBit(&model.isRepG0[state], 1)
				rc.encodeBit(&model.isRepG1[state], 1)
				rc.encodeBit(&model.isRepG2[state], 1)
				d := reps[3]
				reps[3], reps[2], reps[1], reps[0] = reps[2], reps[1], reps[0], d
			}
			model.repLen.encode(&rc, length, posState)
			state = nextStateRep(state)
			return
		}
		dist := back - 4
		rc.encodeBit(&model.isRep[state], 0)
		reps[3], reps[2], reps[1], reps[0] = reps[2], reps[1], reps[0], dist+1
		model.matchLen.encode(&rc, length, posState)
		model.encodeDist(&rc, dist, length)
		state = nextStateMatch(state)
	}

	var opt [optBufSize]lzmaOptNode
	type backStep struct {
		length uint32
		back   uint32
	}
	var stepsBuf [optBufSize]backStep

	for pos < n {
		// Find matches at pos (cur == 0)
		rem := n - pos
		if rem > lzmaMaxMatch {
			rem = lzmaMaxMatch
		}

		// Fast path: check rep0..rep3 for a very long match (>= niceLen)
		var repLens [4]int
		bestRepIdx := -1
		bestRepLen := 0
		for ri := 0; ri < 4; ri++ {
			d := int(reps[ri])
			if d > 0 && d <= pos && src[pos-d] == src[pos] {
				ml := 1 + commonMatchLen(src, pos-d+1, pos+1, rem-1)
				repLens[ri] = ml
				if ml > bestRepLen {
					bestRepLen = ml
					bestRepIdx = ri
				}
			}
		}

		matches := findMatches(pos)
		insertPos(pos)

		if bestRepLen >= niceLen {
			emitOp(pos, uint32(bestRepLen), uint32(bestRepIdx))
			for k := 1; k < bestRepLen; k++ {
				insertPos(pos + k)
			}
			pos += bestRepLen
			continue
		}
		if len(matches) > 0 && int(matches[len(matches)-1].length) >= niceLen {
			m := matches[len(matches)-1]
			emitOp(pos, uint32(m.length), 4+m.dist)
			for k := 1; k < int(m.length); k++ {
				insertPos(pos + k)
			}
			pos += int(m.length)
			continue
		}

		// If no match of length >= 2 and no shortRep0, emit literal immediately (fast!).
		if bestRepLen < 2 && len(matches) == 0 && repLens[0] == 0 {
			emitOp(pos, 1, optBackLit)
			pos++
			continue
		}

		// Helper: extend lenEnd up to target, initializing intermediate nodes to optInfPrice.
		lenEnd := 1
		ensureLenEnd := func(target int) {
			if target >= optBufSize {
				target = optBufSize - 1
			}
			for lenEnd < target {
				lenEnd++
				opt[lenEnd].price = optInfPrice
			}
		}

		// Helper: check op(startCur -> startCur+opLen, back) + lit(1) + rep0(>=2).
		tryOpLitRep0 := func(startCur, opLen int, back uint32, opPrice uint32, afterOpState uint32, rep0Dist uint32) {
			pLit := pos + startCur + opLen
			pNext := pLit + 1
			d := int(rep0Dist)
			if d <= 0 || pNext+2 > n || startCur+opLen+3 >= optBufSize || d > pLit {
				return
			}
			if src[pNext-d] != src[pNext] || src[pNext-d+1] != src[pNext+1] {
				return
			}
			rem2 := n - pNext
			if rem2 > lzmaMaxMatch {
				rem2 = lzmaMaxMatch
			}
			if room := optBufSize - 1 - (startCur + opLen + 1); rem2 > room {
				rem2 = room
			}
			len2 := 2 + commonMatchLen(src, pNext-d+2, pNext+2, rem2-2)
			psLit := uint32(pLit) & lzmaPBMask
			litP := opPrice + lzmaPrice0(model.isMatch[afterOpState][psLit]) +
				model.literalPrice(afterOpState, src[pLit-1], src[pLit], src[pLit-d])
			sAfterLit := nextStateLit(afterOpState)
			psNext := uint32(pNext) & lzmaPBMask
			repHdr := litP + model.repHeaderPrice(0, sAfterLit, psNext)
			ensureLenEnd(startCur + opLen + 1 + len2)
			for l2 := 2; l2 <= len2; l2++ {
				dst := startCur + opLen + 1 + l2
				if dst >= optBufSize {
					break
				}
				p := repHdr + model.repLen.price(uint32(l2), psNext)
				if p < opt[dst].price {
					opt[dst].price = p
					opt[dst].posPrev = uint16(startCur + opLen + 1)
					opt[dst].backPrev = 0
					opt[dst].prev1IsChar = true
					opt[dst].prev2 = true
					opt[dst].posPrev2 = uint16(startCur)
					opt[dst].backPrev2 = back
				}
			}
		}

		// Helper: check lit(startCur -> startCur+1) + rep0(>=2).
		tryLitRep0 := func(startCur int, litPrice uint32, startState uint32, rep0Dist uint32) {
			pNext := pos + startCur + 1
			d := int(rep0Dist)
			if d <= 0 || pNext+2 > n || startCur+3 >= optBufSize || d > pNext {
				return
			}
			if src[pNext-d] != src[pNext] || src[pNext-d+1] != src[pNext+1] {
				return
			}
			rem2 := n - pNext
			if rem2 > lzmaMaxMatch {
				rem2 = lzmaMaxMatch
			}
			if room := optBufSize - 1 - (startCur + 1); rem2 > room {
				rem2 = room
			}
			len2 := 2 + commonMatchLen(src, pNext-d+2, pNext+2, rem2-2)
			sAfterLit := nextStateLit(startState)
			psNext := uint32(pNext) & lzmaPBMask
			repHdr := litPrice + model.repHeaderPrice(0, sAfterLit, psNext)
			ensureLenEnd(startCur + 1 + len2)
			for l2 := 2; l2 <= len2; l2++ {
				dst := startCur + 1 + l2
				if dst >= optBufSize {
					break
				}
				p := repHdr + model.repLen.price(uint32(l2), psNext)
				if p < opt[dst].price {
					opt[dst].price = p
					opt[dst].posPrev = uint16(startCur + 1)
					opt[dst].backPrev = 0
					opt[dst].prev1IsChar = true
					opt[dst].prev2 = false
				}
			}
		}

		// Seed DP window at cur == 0.
		opt[0] = lzmaOptNode{price: 0, state: state, reps: reps}
		lenEnd = 1
		posState0 := uint32(pos) & lzmaPBMask
		var prevB0, matchB0 byte
		if pos > 0 {
			prevB0 = src[pos-1]
		}
		if int(reps[0]) <= pos {
			matchB0 = src[pos-int(reps[0])]
		}
		litP0 := lzmaPrice0(model.isMatch[state][posState0]) + model.literalPrice(state, prevB0, src[pos], matchB0)
		opt[1] = lzmaOptNode{price: litP0, posPrev: 0, backPrev: optBackLit}

		if repLens[0] >= 1 {
			sp := model.shortRep0Price(state, posState0)
			if sp < opt[1].price {
				opt[1].price = sp
				opt[1].posPrev = 0
				opt[1].backPrev = 0
				opt[1].prev1IsChar = false
				opt[1].prev2 = false
			}
		}

		maxCandLen := 1
		if bestRepLen > maxCandLen {
			maxCandLen = bestRepLen
		}
		if len(matches) > 0 && int(matches[len(matches)-1].length) > maxCandLen {
			maxCandLen = int(matches[len(matches)-1].length)
		}
		ensureLenEnd(maxCandLen)
		tryLitRep0(0, litP0, state, reps[0])

		// Seed rep matches from cur == 0
		for ri := 0; ri < 4; ri++ {
			rl := repLens[ri]
			if rl < 2 {
				continue
			}
			if rl >= optBufSize {
				rl = optBufSize - 1
			}
			hdrP := model.repHeaderPrice(ri, state, posState0)
			for l := 2; l <= rl; l++ {
				p := hdrP + model.repLen.price(uint32(l), posState0)
				if p < opt[l].price {
					opt[l].price = p
					opt[l].posPrev = 0
					opt[l].backPrev = uint32(ri)
					opt[l].prev1IsChar = false
					opt[l].prev2 = false
				}
			}
			tryOpLitRep0(0, rl, uint32(ri), hdrP+model.repLen.price(uint32(rl), posState0), nextStateRep(state), reps[ri])
		}

		// Seed normal matches from cur == 0
		if len(matches) > 0 {
			baseMatchP := lzmaPrice1(model.isMatch[state][posState0]) + lzmaPrice0(model.isRep[state])
			l := 2
			for _, m := range matches {
				ml := int(m.length)
				if ml >= optBufSize {
					ml = optBufSize - 1
				}
				for ; l <= ml; l++ {
					p := baseMatchP + model.matchLen.price(uint32(l), posState0) + model.distPrice(m.dist, uint32(l))
					if p < opt[l].price {
						opt[l].price = p
						opt[l].posPrev = 0
						opt[l].backPrev = 4 + m.dist
						opt[l].prev1IsChar = false
						opt[l].prev2 = false
					}
				}
				if ml >= 2 {
					pEnd := baseMatchP + model.matchLen.price(uint32(ml), posState0) + model.distPrice(m.dist, uint32(ml))
					tryOpLitRep0(0, ml, 4+m.dist, pEnd, nextStateMatch(state), m.dist+1)
				}
			}
		}

		// Forward DP loop across cur = 1 .. lenEnd-1
		cur := 0
		for {
			cur++
			if cur == lenEnd || pos+cur >= n {
				break
			}
			curPrice := opt[cur].price
			if curPrice >= optInfPrice {
				insertPos(pos + cur)
				continue
			}

			// Compute exact (curState, curReps) at cur from its optimal predecessor.
			applyBack := func(st uint32, r [4]uint32, bp uint32, opLen int) (uint32, [4]uint32) {
				if bp == optBackLit {
					return nextStateLit(st), r
				}
				if bp < 4 {
					switch bp {
					case 0:
						if opLen == 1 {
							return nextStateShortRep(st), r
						}
						return nextStateRep(st), r
					case 1:
						r[0], r[1] = r[1], r[0]
						return nextStateRep(st), r
					case 2:
						d := r[2]
						r[2], r[1], r[0] = r[1], r[0], d
						return nextStateRep(st), r
					default:
						d := r[3]
						r[3], r[2], r[1], r[0] = r[2], r[1], r[0], d
						return nextStateRep(st), r
					}
				}
				dist := bp - 4
				r[3], r[2], r[1], r[0] = r[2], r[1], r[0], dist+1
				return nextStateMatch(st), r
			}

			var curState uint32
			var curReps [4]uint32
			if opt[cur].prev1IsChar {
				if opt[cur].prev2 {
					pp2 := int(opt[cur].posPrev2)
					opLen := int(opt[cur].posPrev) - 1 - pp2
					curState, curReps = applyBack(opt[pp2].state, opt[pp2].reps, opt[cur].backPrev2, opLen)
					curState = nextStateRep(nextStateLit(curState))
				} else {
					pp0 := int(opt[cur].posPrev) - 1
					curReps = opt[pp0].reps
					curState = nextStateRep(nextStateLit(opt[pp0].state))
				}
			} else {
				pp := int(opt[cur].posPrev)
				curState, curReps = applyBack(opt[pp].state, opt[pp].reps, opt[cur].backPrev, cur-pp)
			}
			opt[cur].state = curState
			opt[cur].reps = curReps

			pCur := pos + cur
			remCur := n - pCur
			if remCur > lzmaMaxMatch {
				remCur = lzmaMaxMatch
			}
			maxRoom := optBufSize - 1 - cur
			if remCur > maxRoom {
				remCur = maxRoom
			}

			// Find matches at pCur
			var curRepLens [4]int
			curBestRep := 0
			for ri := 0; ri < 4; ri++ {
				d := int(curReps[ri])
				if d > 0 && d <= pCur && src[pCur-d] == src[pCur] {
					ml := 1 + commonMatchLen(src, pCur-d+1, pCur+1, remCur-1)
					curRepLens[ri] = ml
					if ml > curBestRep {
						curBestRep = ml
					}
				}
			}
			curMatches := findMatches(pCur)

			// If we hit a long match or near end of DP buffer, stop expanding BEFORE insertPos(pCur)
			// so the next outer iteration starts cleanly at pCur without double-inserting it!
			if curBestRep >= niceLen || (len(curMatches) > 0 && int(curMatches[len(curMatches)-1].length) >= niceLen) {
				lenEnd = cur
				break
			}
			if maxRoom < 2 {
				lenEnd = cur
				break
			}
			insertPos(pCur)

			// Ensure opt slots up to newEnd are initialized.
			newMax := cur + 1
			if cur+curBestRep > newMax {
				newMax = cur + curBestRep
			}
			if len(curMatches) > 0 && cur+int(curMatches[len(curMatches)-1].length) > newMax {
				newMax = cur + int(curMatches[len(curMatches)-1].length)
			}
			ensureLenEnd(newMax)

			posState := uint32(pCur) & lzmaPBMask
			prevB := src[pCur-1]
			var matchB byte
			if int(curReps[0]) <= pCur {
				matchB = src[pCur-int(curReps[0])]
			}

			// 1. Literal transition -> cur+1 (plus lit + rep0)
			lp := curPrice + lzmaPrice0(model.isMatch[curState][posState]) + model.literalPrice(curState, prevB, src[pCur], matchB)
			if lp < opt[cur+1].price {
				opt[cur+1].price = lp
				opt[cur+1].posPrev = uint16(cur)
				opt[cur+1].backPrev = optBackLit
				opt[cur+1].prev1IsChar = false
				opt[cur+1].prev2 = false
			}
			tryLitRep0(cur, lp, curState, curReps[0])

			// 2. ShortRep0 transition -> cur+1
			if curRepLens[0] >= 1 {
				sp := curPrice + model.shortRep0Price(curState, posState)
				if sp < opt[cur+1].price {
					opt[cur+1].price = sp
					opt[cur+1].posPrev = uint16(cur)
					opt[cur+1].backPrev = 0
					opt[cur+1].prev1IsChar = false
					opt[cur+1].prev2 = false
				}
			}

			// 3. Rep0..Rep3 transitions (plus rep + lit + rep0)
			for ri := 0; ri < 4; ri++ {
				rl := curRepLens[ri]
				if rl < 2 {
					continue
				}
				if cur+rl >= optBufSize {
					rl = optBufSize - 1 - cur
				}
				hdrP := curPrice + model.repHeaderPrice(ri, curState, posState)
				for l := 2; l <= rl; l++ {
					p := hdrP + model.repLen.price(uint32(l), posState)
					if p < opt[cur+l].price {
						opt[cur+l].price = p
						opt[cur+l].posPrev = uint16(cur)
						opt[cur+l].backPrev = uint32(ri)
						opt[cur+l].prev1IsChar = false
						opt[cur+l].prev2 = false
					}
				}
				tryOpLitRep0(cur, rl, uint32(ri), hdrP+model.repLen.price(uint32(rl), posState), nextStateRep(curState), curReps[ri])
			}

			// 4. Normal match transitions (plus match + lit + rep0)
			if len(curMatches) > 0 {
				baseMatchP := curPrice + lzmaPrice1(model.isMatch[curState][posState]) + lzmaPrice0(model.isRep[curState])
				l := 2
				for _, m := range curMatches {
					ml := int(m.length)
					if cur+ml >= optBufSize {
						ml = optBufSize - 1 - cur
					}
					for ; l <= ml; l++ {
						p := baseMatchP + model.matchLen.price(uint32(l), posState) + model.distPrice(m.dist, uint32(l))
						if p < opt[cur+l].price {
							opt[cur+l].price = p
							opt[cur+l].posPrev = uint16(cur)
							opt[cur+l].backPrev = 4 + m.dist
							opt[cur+l].prev1IsChar = false
							opt[cur+l].prev2 = false
						}
					}
					if ml >= 2 {
						pEnd := baseMatchP + model.matchLen.price(uint32(ml), posState) + model.distPrice(m.dist, uint32(ml))
						tryOpLitRep0(cur, ml, 4+m.dist, pEnd, nextStateMatch(curState), m.dist+1)
					}
				}
			}
		}

		// Backtrack from lenEnd to 0 to extract optimal op sequence.
		nSteps := 0
		k := lenEnd
		for k > 0 {
			nd := &opt[k]
			pp := int(nd.posPrev)
			if nd.prev1IsChar {
				stepsBuf[nSteps] = backStep{length: uint32(k - pp), back: 0}
				nSteps++
				stepsBuf[nSteps] = backStep{length: 1, back: optBackLit}
				nSteps++
				if nd.prev2 {
					pp2 := int(nd.posPrev2)
					stepsBuf[nSteps] = backStep{length: uint32(pp - 1 - pp2), back: nd.backPrev2}
					nSteps++
					k = pp2
				} else {
					k = pp - 1
				}
			} else {
				stepsBuf[nSteps] = backStep{length: uint32(k - pp), back: nd.backPrev}
				nSteps++
				k = pp
			}
		}
		for i := nSteps - 1; i >= 0; i-- {
			st := stepsBuf[i]
			emitOp(pos, st.length, st.back)
			pos += int(st.length)
		}
	}

	rc.flush()
	return rc.buf, lzmaPropByte, nil
}

// lzma1DecodeRawFast decodes a raw LZMA1 stream directly into rawLen bytes
// with zero external dependencies (supporting any lc+lp <= 4, pb <= 4).
func lzma1DecodeRawFast(src []byte, rawLen int, prop byte) ([]byte, error) {
	if rawLen < 0 {
		return nil, errors.New("lzma: negative raw length")
	}
	if rawLen == 0 {
		return nil, nil
	}
	if prop >= 225 || len(src) < 5 || src[0] != 0 {
		return nil, errors.New("lzma: invalid stream header or properties")
	}
	lc := uint32(prop % 9)
	rem := uint32(prop / 9)
	lp := rem % 5
	pb := rem / 5
	if lc+lp > 4 || pb > 4 {
		return nil, errors.New("lzma: unsupported lc/lp/pb properties")
	}

	const maxPB = 16
	type lenDec struct {
		choice  uint16
		choice2 uint16
		low     [maxPB][8]uint16
		mid     [maxPB][8]uint16
		high    [256]uint16
	}
	initLenDec := func(ld *lenDec) {
		ld.choice = lzmaProbInit
		ld.choice2 = lzmaProbInit
		for i := range ld.low {
			for j := range ld.low[i] {
				ld.low[i][j] = lzmaProbInit
				ld.mid[i][j] = lzmaProbInit
			}
		}
		for i := range ld.high {
			ld.high[i] = lzmaProbInit
		}
	}

	var (
		isMatch    [lzmaNumStates][maxPB]uint16
		isRep      [lzmaNumStates]uint16
		isRepG0    [lzmaNumStates]uint16
		isRepG1    [lzmaNumStates]uint16
		isRepG2    [lzmaNumStates]uint16
		isRep0Long [lzmaNumStates][maxPB]uint16
		posSlot    [4][64]uint16
		specPos    [128]uint16
		align      [16]uint16
		matchLen   lenDec
		repLen     lenDec
	)
	for i := range isMatch {
		for j := range isMatch[i] {
			isMatch[i][j] = lzmaProbInit
			isRep0Long[i][j] = lzmaProbInit
		}
		isRep[i] = lzmaProbInit
		isRepG0[i] = lzmaProbInit
		isRepG1[i] = lzmaProbInit
		isRepG2[i] = lzmaProbInit
	}
	for i := range posSlot {
		for j := range posSlot[i] {
			posSlot[i][j] = lzmaProbInit
		}
	}
	for i := range specPos {
		specPos[i] = lzmaProbInit
	}
	for i := range align {
		align[i] = lzmaProbInit
	}
	initLenDec(&matchLen)
	initLenDec(&repLen)
	litProbs := make([]uint16, 768<<(lc+lp))
	for i := range litProbs {
		litProbs[i] = lzmaProbInit
	}

	cur := 5
	overrun := 0
	rng := uint32(0xFFFFFFFF)
	code := uint32(src[1])<<24 | uint32(src[2])<<16 | uint32(src[3])<<8 | uint32(src[4])

	getBit := func(p *uint16) uint32 {
		ttt := uint32(*p)
		bound := (rng >> 11) * ttt
		var bit uint32
		if code < bound {
			rng = bound
			*p = uint16(ttt + ((2048 - ttt) >> 5))
			bit = 0
		} else {
			rng -= bound
			code -= bound
			*p = uint16(ttt - (ttt >> 5))
			bit = 1
		}
		if rng < lzmaTopValue {
			rng <<= 8
			var nb byte
			if cur < len(src) {
				nb = src[cur]
				cur++
			} else {
				overrun++
			}
			code = (code << 8) | uint32(nb)
		}
		return bit
	}

	getTree := func(probs []uint16, limit uint32) uint32 {
		sym := uint32(1)
		for sym < limit {
			sym = (sym << 1) | getBit(&probs[sym])
		}
		return sym - limit
	}

	getRevTree := func(probs []uint16, bits int) uint32 {
		m := uint32(1)
		var out uint32
		for i := 0; i < bits; i++ {
			b := getBit(&probs[m])
			m = (m << 1) | b
			out |= b << uint(i)
		}
		return out
	}

	dst := make([]byte, rawLen)
	pbMask := (uint32(1) << pb) - 1
	lpMask := (uint32(1) << lp) - 1
	var state uint32
	rep0, rep1, rep2, rep3 := uint32(1), uint32(1), uint32(1), uint32(1)
	pos := 0

	for pos < rawLen {
		posState := uint32(pos) & pbMask
		if getBit(&isMatch[state][posState]) == 0 {
			var prev byte
			if pos > 0 {
				prev = dst[pos-1]
			}
			litIdx := ((uint32(pos) & lpMask) << lc) + (uint32(prev) >> (8 - lc))
			lpTab := litProbs[768*litIdx:]
			sym := uint32(1)
			if state >= 7 {
				if uint64(rep0) > uint64(pos) {
					return nil, errors.New("lzma: invalid rep0 in literal match")
				}
				matchB := uint32(dst[pos-int(rep0)])
				offs := uint32(0x100)
				for sym < 0x100 {
					matchB <<= 1
					bit := matchB & offs
					b := getBit(&lpTab[offs+bit+sym])
					sym = (sym << 1) | b
					if b != 0 {
						offs &= bit
					} else {
						offs &= ^bit
					}
				}
				sym &= 0xFF
			} else {
				sym = getTree(lpTab, 0x100)
			}
			dst[pos] = byte(sym)
			pos++
			state = nextStateLit(state)
			continue
		}

		var ld *lenDec
		isRepBranch := false
		if getBit(&isRep[state]) == 0 {
			rep3, rep2, rep1 = rep2, rep1, rep0
			ld = &matchLen
			state = nextStateMatch(state)
		} else {
			isRepBranch = true
			if getBit(&isRepG0[state]) == 0 {
				if getBit(&isRep0Long[state][posState]) == 0 {
					if uint64(rep0) > uint64(pos) {
						return nil, errors.New("lzma: invalid shortRep0 distance")
					}
					dst[pos] = dst[pos-int(rep0)]
					pos++
					state = nextStateShortRep(state)
					continue
				}
			} else {
				var dist uint32
				if getBit(&isRepG1[state]) == 0 {
					dist = rep1
				} else {
					if getBit(&isRepG2[state]) == 0 {
						dist = rep2
					} else {
						dist = rep3
						rep3 = rep2
					}
					rep2 = rep1
				}
				rep1 = rep0
				rep0 = dist
			}
			ld = &repLen
			state = nextStateRep(state)
		}

		var length uint32
		if getBit(&ld.choice) == 0 {
			length = getTree(ld.low[posState][:], 8) + 2
		} else if getBit(&ld.choice2) == 0 {
			length = getTree(ld.mid[posState][:], 8) + 10
		} else {
			length = getTree(ld.high[:], 256) + 18
		}

		if !isRepBranch {
			lenState := length - 2
			if lenState > 3 {
				lenState = 3
			}
			slot := getTree(posSlot[lenState][:], 64)
			if slot < 4 {
				rep0 = slot + 1
			} else {
				numBits := int((slot >> 1) - 1)
				dist := (2 | (slot & 1)) << uint(numBits)
				if slot < 14 {
					dist |= getRevTree(specPos[dist-slot:], numBits)
				} else {
					dBits := numBits - 4
					var direct uint32
					for i := 0; i < dBits; i++ {
						rng >>= 1
						t := (code - rng) >> 31
						code -= rng & (t - 1)
						direct = (direct << 1) | (1 - t)
						if rng < lzmaTopValue {
							rng <<= 8
							var nb byte
							if cur < len(src) {
								nb = src[cur]
								cur++
							} else {
								overrun++
							}
							code = (code << 8) | uint32(nb)
						}
					}
					dist += (direct << 4) | getRevTree(align[:], 4)
					if dist == 0xFFFFFFFF {
						break
					}
				}
				rep0 = dist + 1
			}
		}

		if overrun > 4 {
			return nil, errors.New("lzma: truncated stream")
		}
		if rep0 == 0 || uint64(rep0) > uint64(pos) || uint64(length) > uint64(rawLen-pos) {
			return nil, errors.New("lzma: corrupt match bounds")
		}
		for i := uint32(0); i < length; i++ {
			dst[pos] = dst[pos-int(rep0)]
			pos++
		}
	}
	if pos != rawLen || overrun > 4 {
		return nil, errors.New("lzma: truncated stream")
	}
	return dst, nil
}
