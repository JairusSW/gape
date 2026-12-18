// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 gape authors and contributors

package ape

import "encoding/binary"

// FilterBCJARM64 identifies the bijective ARM64 BL/ADRP branch-call-jump pre-filter.
const FilterBCJARM64 = "bcj-arm64"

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
