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
	"fmt"
	"sync"
)

const (
	glzmMagic      = 0x4D5A4C47 // "GLZM" little-endian
	glzmHeaderSize = 8
	glzmEntrySize  = 12
	glzmMaxFrames  = 4
	glzmMaxRawSize = 512 << 20
)

// lzma1EncodeRaw compresses a single chunk using go-ape's pure-Go optimal-DP
// hc2+hc3+hc4 LZMA1 encoder (lc=3, lp=0, pb=2).
func lzma1EncodeRaw(chunk []byte) ([]byte, byte, error) {
	return lzma1EncodeRawFast(chunk)
}

func lzma1DecodeRaw(comp []byte, rawLen int, prop byte) ([]byte, error) {
	return lzma1DecodeRawFast(comp, rawLen, prop)
}

// packGLZM encodes chunks in parallel into a GLZM multi-frame LZMA1 container.
func packGLZM(chunks [][]byte) ([]byte, error) {
	n := len(chunks)
	if n == 0 || n > glzmMaxFrames {
		return nil, fmt.Errorf("lzma: invalid frame count %d", n)
	}
	compFrames := make([][]byte, n)
	props := make([]byte, n)
	errs := make([]error, n)

	var wg sync.WaitGroup
	for i := range chunks {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			c, p, err := lzma1EncodeRaw(chunks[idx])
			compFrames[idx] = c
			props[idx] = p
			errs[idx] = err
		}(i)
	}
	wg.Wait()

	total := glzmHeaderSize + n*glzmEntrySize
	for i := range compFrames {
		if errs[i] != nil {
			return nil, errs[i]
		}
		total += len(compFrames[i])
	}

	out := make([]byte, total)
	binary.LittleEndian.PutUint32(out[0:4], glzmMagic)
	binary.LittleEndian.PutUint32(out[4:8], uint32(n))
	tp := glzmHeaderSize
	for i := range compFrames {
		binary.LittleEndian.PutUint32(out[tp:tp+4], uint32(len(compFrames[i])))
		binary.LittleEndian.PutUint32(out[tp+4:tp+8], uint32(len(chunks[i])))
		binary.LittleEndian.PutUint32(out[tp+8:tp+12], uint32(props[i]))
		tp += glzmEntrySize
	}
	dp := glzmHeaderSize + n*glzmEntrySize
	for _, c := range compFrames {
		copy(out[dp:], c)
		dp += len(c)
	}
	return out, nil
}

// lzmaBytes compresses src into a 1..4-frame parallel GLZM LZMA1 container.
func lzmaBytes(src []byte) ([]byte, error) {
	if len(src) == 0 {
		return nil, errors.New("lzma: empty input")
	}
	chunk := parallelChunkSize(len(src), CompressionLZMA)
	var chunks [][]byte
	for off := 0; off < len(src); off += chunk {
		end := off + chunk
		if end > len(src) {
			end = len(src)
		}
		chunks = append(chunks, src[off:end])
	}
	return packGLZM(chunks)
}

// decompressLZMA decodes a GLZM container into a single contiguous byte slice.
func decompressLZMA(data []byte, sizeHint int64) ([]byte, error) {
	if len(data) < glzmHeaderSize {
		return nil, errors.New("lzma: truncated GLZM header")
	}
	if binary.LittleEndian.Uint32(data[0:4]) != glzmMagic {
		return nil, errors.New("lzma: invalid GLZM magic")
	}
	n := int(binary.LittleEndian.Uint32(data[4:8]))
	if n <= 0 || n > glzmMaxFrames {
		return nil, fmt.Errorf("lzma: invalid GLZM frame count %d", n)
	}
	dataStart := glzmHeaderSize + n*glzmEntrySize
	if dataStart > len(data) {
		return nil, errors.New("lzma: truncated GLZM frame table")
	}

	type frameDesc struct {
		compOff int64
		compLen int64
		rawLen  int64
		prop    byte
	}
	frames := make([]frameDesc, n)
	off := int64(dataStart)
	dataLen := int64(len(data))
	maxRaw := int64(glzmMaxRawSize)
	if sizeHint > 0 {
		// Allow EXDiff streams up to 2x sizeHint + 64 MiB (clamped to 512 MiB).
		if capHint := sizeHint*2 + (64 << 20); capHint > 0 && capHint < maxRaw {
			maxRaw = capHint
		}
	}
	var totalRaw int64
	for i := 0; i < n; i++ {
		tp := glzmHeaderSize + i*glzmEntrySize
		cl := int64(binary.LittleEndian.Uint32(data[tp : tp+4]))
		rl := int64(binary.LittleEndian.Uint32(data[tp+4 : tp+8]))
		pr := byte(binary.LittleEndian.Uint32(data[tp+8 : tp+12]))
		if cl < 5 || cl > dataLen-off || rl > maxRaw-totalRaw {
			return nil, errors.New("lzma: invalid GLZM frame bounds")
		}
		frames[i] = frameDesc{compOff: off, compLen: cl, rawLen: rl, prop: pr}
		off += cl
		totalRaw += rl
	}
	if off != dataLen {
		return nil, errors.New("lzma: trailing bytes after GLZM frames")
	}

	out := make([]byte, totalRaw)
	errs := make([]error, n)
	var wg sync.WaitGroup
	var dstOff int64
	for i, f := range frames {
		myDstOff := dstOff
		dstOff += f.rawLen
		wg.Add(1)
		go func(idx int, fd frameDesc, dOff int64) {
			defer wg.Done()
			dec, err := lzma1DecodeRaw(data[fd.compOff:fd.compOff+fd.compLen], int(fd.rawLen), fd.prop)
			if err != nil {
				errs[idx] = err
				return
			}
			copy(out[dOff:dOff+fd.rawLen], dec)
		}(i, f, myDstOff)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// exdiffCompressLZMA encodes newData against idx as 1..4 independent LZMA1-compressed GXDF chunks.
func exdiffCompressLZMA(idx *suffixIndex, newData []byte) ([]byte, error) {
	if len(idx.data) == 0 || len(newData) == 0 {
		return nil, errors.New("exdiff: empty input")
	}
	chunk := parallelChunkSize(len(newData), CompressionLZMA)
	type span struct{ off, end int }
	var spans []span
	for off := 0; off < len(newData); off += chunk {
		end := off + chunk
		if end > len(newData) {
			end = len(newData)
		}
		spans = append(spans, span{off: off, end: end})
	}
	gxdfs := make([][]byte, len(spans))
	var wg sync.WaitGroup
	for i, sp := range spans {
		wg.Add(1)
		go func(i int, sp span) {
			defer wg.Done()
			gxdfs[i] = exdiffEncodeChunk(idx, newData[sp.off:sp.end], uint32(sp.off))
		}(i, sp)
	}
	wg.Wait()
	return packGLZM(gxdfs)
}

// exdiffDecompressLZMA decodes a GLZM-compressed GXDF stream against old into rawSize bytes.
func exdiffDecompressLZMA(comp []byte, old []byte, rawSize int64) ([]byte, error) {
	if rawSize < 0 {
		return nil, errors.New("exdiff: negative output size")
	}
	stream, err := decompressLZMA(comp, rawSize)
	if err != nil {
		return nil, err
	}
	return applyEXDiffStream(stream, old, rawSize)
}
