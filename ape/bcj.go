// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 gape authors and contributors

package ape

import "encoding/binary"

const (
	// FilterBCJARM64 identifies the bijective ARM64 BL/ADRP branch-call-jump pre-filter.
	FilterBCJARM64 = "bcj-arm64"
	// FilterBCJX86 identifies the bijective x86/x86-64 E8/E9 CALL/JMP pre-filter.
	FilterBCJX86 = "bcj-x86"
	// FilterEXDiffBCJX86 combines EXDiff with the bijective x86/x86-64 BCJ pre-filter.
	FilterEXDiffBCJX86 = "exdiff+bcj-x86"
)

// zstdParallelChunkSize returns the 4 KiB-aligned chunk stride used for 4-frame parallel
// Zstd, EXDiff, and chunked x86 BCJ filtering. Payloads < 512 KiB use a single frame.
func zstdParallelChunkSize(n int) int {
	const parallelFrames = 4
	if n < (512 << 10) {
		return n
	}
	return ((n+parallelFrames-1)/parallelFrames + 4095) &^ 4095
}

func x86TestMSByte(b byte) bool {
	return b == 0x00 || b == 0xFF
}

var (
	x86MaskToBit     = [8]uint32{0, 1, 2, 2, 3, 3, 3, 3}
	x86MaskToAllowed = [8]bool{true, true, true, false, true, false, false, false}
)

// bcjX86TransformAt applies the bijective XZ/LZMA2 x86 E8/E9 CALL/JMP filter in-place
// on buf[0:len(buf)] assuming it starts at offset baseOff.
func bcjX86TransformAt(buf []byte, baseOff int, encode bool) {
	if len(buf) < 5 {
		return
	}
	var prevMask uint32
	prevPos := -5
	limit := len(buf) - 5
	for i := 0; i <= limit; {
		if (buf[i] & 0xFE) != 0xE8 {
			i++
			continue
		}
		diff := i - prevPos
		if diff > 3 {
			prevMask = 0
		} else {
			prevMask = (prevMask << (diff - 1)) & 7
			if prevMask != 0 {
				if !x86MaskToAllowed[prevMask] || x86TestMSByte(buf[i+4-int(x86MaskToBit[prevMask])]) {
					prevPos = i
					prevMask = (prevMask << 1) | 1
					i++
					continue
				}
			}
		}
		prevPos = i
		if x86TestMSByte(buf[i+4]) {
			src := uint32(buf[i+4])<<24 | uint32(buf[i+3])<<16 | uint32(buf[i+2])<<8 | uint32(buf[i+1])
			var dest uint32
			for {
				if encode {
					dest = src + uint32(baseOff+i+5)
				} else {
					dest = src - uint32(baseOff+i+5)
				}
				if prevMask == 0 {
					break
				}
				idx := x86MaskToBit[prevMask] * 8
				b := byte(dest >> (24 - idx))
				if !x86TestMSByte(b) {
					break
				}
				src = dest ^ ((uint32(1) << (32 - idx)) - 1)
			}
			buf[i+4] = byte(^(((dest >> 24) & 1) - 1))
			buf[i+3] = byte(dest >> 16)
			buf[i+2] = byte(dest >> 8)
			buf[i+1] = byte(dest)
			i += 5
		} else {
			prevMask = (prevMask << 1) | 1
			i++
		}
	}
}

// bcjX86EncodeChunked applies bcjX86TransformAt independently to each parallel Zstd frame chunk
// so multi-threaded native loaders can decode BCJ in parallel without cross-frame dependencies.
func bcjX86EncodeChunked(src []byte) []byte {
	out := make([]byte, len(src))
	copy(out, src)
	if len(out) == 0 {
		return out
	}
	chunk := zstdParallelChunkSize(len(out))
	for off := 0; off < len(out); off += chunk {
		end := off + chunk
		if end > len(out) {
			end = len(out)
		}
		bcjX86TransformAt(out[off:end], off, true)
	}
	return out
}

// bcjX86DecodeChunked reverses bcjX86EncodeChunked in-place.
func bcjX86DecodeChunked(buf []byte) {
	if len(buf) == 0 {
		return
	}
	chunk := zstdParallelChunkSize(len(buf))
	for off := 0; off < len(buf); off += chunk {
		end := off + chunk
		if end > len(buf) {
			end = len(buf)
		}
		bcjX86TransformAt(buf[off:end], off, false)
	}
}

func filterHasBCJ(f string) bool {
	return f == FilterBCJARM64 || f == FilterEXDiffBCJARM64 || f == FilterBCJX86 || f == FilterEXDiffBCJX86
}

func filterHasEXDiff(f string) bool {
	return f == FilterEXDiff || f == FilterEXDiffBCJARM64 || f == FilterEXDiffBCJX86
}

// bcjARM64Encode applies a 100% bijective in-place ARM64 BL + ADRP relative-to-absolute
// transform so identical call targets and PC-relative data references across .text
// share identical bytes before Zstd compression.
func bcjARM64Encode(src []byte) []byte {
	out := make([]byte, len(src))
	copy(out, src)
	n := len(out) &^ 3
	for i := 0; i < n; i += 4 {
		ins := binary.LittleEndian.Uint32(out[i : i+4])
		if (ins & 0xFC000000) == 0x94000000 { // BL imm26
			imm := ins & 0x03FFFFFF
			abs := (imm + uint32(i>>2)) & 0x03FFFFFF
			binary.LittleEndian.PutUint32(out[i:i+4], (ins&0xFC000000)|abs)
		} else if (ins & 0x9F000000) == 0x90000000 { // ADRP imm21
			immlo := (ins >> 29) & 3
			immhi := (ins >> 5) & 0x7FFFF
			imm := (immhi << 2) | immlo
			p := (imm + uint32(i>>12)) & 0x1FFFFF
			nins := (ins & 0x9F00001F) | ((p & 3) << 29) | (((p >> 2) & 0x7FFFF) << 5)
			binary.LittleEndian.PutUint32(out[i:i+4], nins)
		}
	}
	return out
}

// bcjARM64Decode reverses bcjARM64Encode in-place.
func bcjARM64Decode(buf []byte) {
	n := len(buf) &^ 3
	for i := 0; i < n; i += 4 {
		ins := binary.LittleEndian.Uint32(buf[i : i+4])
		if (ins & 0xFC000000) == 0x94000000 { // BL imm26
			abs := ins & 0x03FFFFFF
			imm := (abs - uint32(i>>2)) & 0x03FFFFFF
			binary.LittleEndian.PutUint32(buf[i:i+4], (ins&0xFC000000)|imm)
		} else if (ins & 0x9F000000) == 0x90000000 { // ADRP imm21
			immlo := (ins >> 29) & 3
			immhi := (ins >> 5) & 0x7FFFF
			p := (immhi << 2) | immlo
			imm := (p - uint32(i>>12)) & 0x1FFFFF
			nins := (ins & 0x9F00001F) | ((imm & 3) << 29) | (((imm >> 2) & 0x7FFFF) << 5)
			binary.LittleEndian.PutUint32(buf[i:i+4], nins)
		}
	}
}
