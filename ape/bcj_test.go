// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 Jairus Tanaka <me@jairus.dev>

package ape

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"testing"
)

func TestBCJARM64RoundTrip(t *testing.T) {
	// Test all instruction classes: BL (0x94..0x97), ADRP (0x90/0xB0/0xD0/0xF0),
	// non-matching instructions, edge immediates, and trailing non-4-byte bytes.
	rng := rand.New(rand.NewSource(42))
	for _, size := range []int{0, 3, 4, 16, 4095, 4096, 8192 + 3, 65536} {
		orig := make([]byte, size)
		for i := 0; i+4 <= size; i += 4 {
			switch (i / 4) % 5 {
			case 0:
				// BL with arbitrary 26-bit immediate
				w := uint32(0x94000000) | (rng.Uint32() & 0x03FFFFFF)
				binary.LittleEndian.PutUint32(orig[i:], w)
			case 1:
				// ADRP with arbitrary immlo/immhi/Rd
				w := uint32(0x90000000) | ((rng.Uint32() & 3) << 29) | ((rng.Uint32() & 0x7FFFF) << 5) | (rng.Uint32() & 0x1F)
				binary.LittleEndian.PutUint32(orig[i:], w)
			default:
				binary.LittleEndian.PutUint32(orig[i:], rng.Uint32())
			}
		}
		for i := size &^ 3; i < size; i++ {
			orig[i] = byte(i * 37)
		}

		enc := bcjARM64Encode(orig)
		if len(enc) != len(orig) {
			t.Fatalf("size %d: encoded length %d != %d", size, len(enc), len(orig))
		}
		dec := make([]byte, len(enc))
		copy(dec, enc)
		bcjARM64Decode(dec)
		if !bytes.Equal(dec, orig) {
			t.Fatalf("size %d: BCJ ARM64 round-trip mismatch", size)
		}
	}
}

func TestBCJARM64NormalizesRepeatedBL(t *testing.T) {
	// Two BL instructions at different offsets targeting the SAME target address
	// must encode to the EXACT SAME 32-bit word!
	const targetOff = 0x10000
	buf := make([]byte, 0x2000)
	for _, pc := range []int{0x100, 0x200, 0x1400} {
		rel := uint32((targetOff-pc)>>2) & 0x03FFFFFF
		binary.LittleEndian.PutUint32(buf[pc:], 0x94000000|rel)
	}
	enc := bcjARM64Encode(buf)
	w0 := binary.LittleEndian.Uint32(enc[0x100:])
	w1 := binary.LittleEndian.Uint32(enc[0x200:])
	w2 := binary.LittleEndian.Uint32(enc[0x1400:])
	if w0 != w1 || w1 != w2 {
		t.Fatalf("expected identical encoded BL words for same target, got %08x %08x %08x", w0, w1, w2)
	}
}

func TestZstdMultiFrameRoundTrip(t *testing.T) {
	// Verify >= 512 KiB payloads encode as 4 concatenated Zstd frames and decode cleanly.
	raw := make([]byte, 600<<10)
	for i := range raw {
		raw[i] = byte((i*13 + i/257) & 0xFF)
	}
	comp, err := zstdBytes(raw, nil)
	if err != nil {
		t.Fatalf("zstdBytes: %v", err)
	}
	// Count Zstd frame magic occurrences (0xFD2FB528 little-endian: 28 B5 2F FD).
	magic := []byte{0x28, 0xB5, 0x2F, 0xFD}
	frames := bytes.Count(comp, magic)
	if frames < 4 {
		t.Fatalf("expected >= 4 Zstd frames for 600 KiB payload, got %d", frames)
	}
	dec, err := decompressZstd(comp, nil, int64(len(raw)))
	if err != nil {
		t.Fatalf("decompressZstd: %v", err)
	}
	if !bytes.Equal(dec, raw) {
		t.Fatalf("multi-frame zstd round-trip mismatch")
	}
}

func TestEXDiffRoundTripAndCompression(t *testing.T) {
	// Simulate two 600 KiB executables where functions shifted by +0x1200 and
	// relative offsets shifted by a constant delta.
	rng := rand.New(rand.NewSource(99))
	oldBin := make([]byte, 600<<10)
	for i := range oldBin {
		oldBin[i] = byte(rng.Intn(256))
	}
	newBin := make([]byte, 600<<10)
	// Copy most blocks from shifted positions with small constant deltas (like CALL rel32).
	copy(newBin[0x1200:], oldBin[:len(oldBin)-0x1200])
	for i := 0x1200; i+4 < len(newBin); i += 64 {
		newBin[i] += 0x10
		newBin[i+1] += 0x02
	}
	idx := newSuffixIndex(oldBin)
	comp, err := exdiffCompress(idx, newBin)
	if err != nil {
		t.Fatalf("exdiffCompress: %v", err)
	}
	if len(comp) >= len(newBin)/4 {
		t.Fatalf("expected strong EXDiff compression, got %d / %d", len(comp), len(newBin))
	}
	dec, err := exdiffDecompress(comp, oldBin, int64(len(newBin)))
	if err != nil {
		t.Fatalf("exdiffDecompress: %v", err)
	}
	if !bytes.Equal(dec, newBin) {
		t.Fatalf("EXDiff round-trip mismatch")
	}
}

func TestBCJX86RoundTrip(t *testing.T) {
	rng := rand.New(rand.NewSource(123))
	for _, size := range []int{0, 4, 5, 64, 4095, 4096, 65536, 600 << 10} {
		orig := make([]byte, size)
		for i := 0; i < size; i++ {
			switch i % 11 {
			case 0:
				orig[i] = 0xE8 // CALL rel32
			case 5:
				orig[i] = 0xE9 // JMP rel32
			case 4, 9:
				if rng.Intn(2) == 0 {
					orig[i] = 0x00
				} else {
					orig[i] = 0xFF
				}
			default:
				orig[i] = byte(rng.Intn(256))
			}
		}
		enc := bcjX86EncodeChunked(orig)
		if len(enc) != len(orig) {
			t.Fatalf("size %d: len %d != %d", size, len(enc), len(orig))
		}
		dec := make([]byte, len(enc))
		copy(dec, enc)
		bcjX86DecodeChunked(dec)
		if !bytes.Equal(dec, orig) {
			t.Fatalf("size %d: BCJ x86 round-trip mismatch", size)
		}
		encL := bcjX86EncodeChunkedFor(orig, CompressionLZMA)
		decL := append([]byte(nil), encL...)
		bcjX86DecodeChunkedFor(decL, CompressionLZMA)
		if !bytes.Equal(decL, orig) {
			t.Fatalf("size %d: BCJ x86 (LZMA chunks) round-trip mismatch", size)
		}
	}
}

func TestLZMAAndEXDiffLZMARoundTrip(t *testing.T) {
	rng := rand.New(rand.NewSource(777))
	oldBin := make([]byte, 256<<10)
	for i := range oldBin {
		oldBin[i] = byte(rng.Intn(256))
	}
	// Repeat structured patterns so optimal DP exercises lit+rep0, rep, and normal matches.
	for i := 0; i+16 < len(oldBin); i += 64 {
		copy(oldBin[i:i+16], []byte{0x48, 0x8D, 0x05, 0x10, 0x20, 0x00, 0x00, 0xE8, 0x01, 0x02, 0x00, 0x00, 0x83, 0x3D, 0x04, 0x00})
	}

	comp, err := lzmaBytes(oldBin)
	if err != nil {
		t.Fatalf("lzmaBytes: %v", err)
	}
	dec, err := decompressLZMA(comp, int64(len(oldBin)))
	if err != nil {
		t.Fatalf("decompressLZMA: %v", err)
	}
	if !bytes.Equal(dec, oldBin) {
		t.Fatalf("LZMA round-trip mismatch")
	}

	newBin := make([]byte, len(oldBin))
	copy(newBin[0x400:], oldBin[:len(oldBin)-0x400])
	for i := 0x400; i+4 < len(newBin); i += 64 {
		newBin[i] += 0x08
	}
	idx := newSuffixIndex(oldBin)
	exComp, err := exdiffCompressLZMA(idx, newBin)
	if err != nil {
		t.Fatalf("exdiffCompressLZMA: %v", err)
	}
	if len(exComp) >= len(newBin)/4 {
		t.Fatalf("expected strong EXDiff+LZMA compression, got %d / %d", len(exComp), len(newBin))
	}
	exDec, err := exdiffDecompressLZMA(exComp, oldBin, int64(len(newBin)))
	if err != nil {
		t.Fatalf("exdiffDecompressLZMA: %v", err)
	}
	if !bytes.Equal(exDec, newBin) {
		t.Fatalf("EXDiff+LZMA round-trip mismatch")
	}
}
