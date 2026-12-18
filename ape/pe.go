// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 Jairus Tanaka <me@jairus.dev>

package ape

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	dosHeaderSize       = 64
	peSignatureSize     = 4
	coffFileHeaderSize  = 20
	sectionHeaderSize   = 40
	pe32PlusMagic       = 0x020B
	peCharacteristicExe = 0x0002
	peCharacteristicDLL = 0x2000

	dataDirSecurityIndex = 4
	dataDirDebugIndex    = 6
	debugDirectorySize   = 28
)

// relocatePE embeds headerStub into the DOS stub of a PE32+ executable by moving
// the NT headers and section headers forward to peOffset and shifting all raw file
// offsets by a constant multiple of FileAlignment. Virtual addresses are unchanged.
// Returns the relocated image, peOffset (e_lfanew), and rawBase (file offset of
// the immutable raw section payload).
func relocatePE(peData []byte, headerStub []byte) ([]byte, uint32, uint32, error) {
	if len(peData) < dosHeaderSize {
		return nil, 0, 0, errors.New("input too small to be a PE executable")
	}
	if peData[0] != 'M' || peData[1] != 'Z' {
		return nil, 0, 0, errors.New("input missing MZ signature")
	}
	if len(headerStub) < dosHeaderSize {
		return nil, 0, 0, fmt.Errorf("header stub too small (%d < %d)", len(headerStub), dosHeaderSize)
	}

	oldPEOffset := binary.LittleEndian.Uint32(peData[0x3C:0x40])
	if int64(oldPEOffset)+peSignatureSize+coffFileHeaderSize > int64(len(peData)) {
		return nil, 0, 0, fmt.Errorf("invalid e_lfanew %#x", oldPEOffset)
	}
	if string(peData[oldPEOffset:oldPEOffset+4]) != "PE\x00\x00" {
		return nil, 0, 0, fmt.Errorf("missing PE signature at %#x", oldPEOffset)
	}

	coffOff := oldPEOffset + peSignatureSize
	numSections := binary.LittleEndian.Uint16(peData[coffOff+2 : coffOff+4])
	ptrSymTab := binary.LittleEndian.Uint32(peData[coffOff+8 : coffOff+12])
	sizeOptHdr := binary.LittleEndian.Uint16(peData[coffOff+16 : coffOff+18])
	characteristics := binary.LittleEndian.Uint16(peData[coffOff+18 : coffOff+20])

	if numSections == 0 {
		return nil, 0, 0, errors.New("PE has zero sections")
	}
	if characteristics&peCharacteristicExe == 0 {
		return nil, 0, 0, errors.New("PE is not an executable image")
	}
	if characteristics&peCharacteristicDLL != 0 {
		return nil, 0, 0, errors.New("PE DLLs are not supported as APE executables")
	}

	optOff := coffOff + coffFileHeaderSize
	if int64(optOff)+int64(sizeOptHdr) > int64(len(peData)) || sizeOptHdr < 112 {
		return nil, 0, 0, fmt.Errorf("invalid OptionalHeader size %d", sizeOptHdr)
	}
	magic := binary.LittleEndian.Uint16(peData[optOff : optOff+2])
	if magic != pe32PlusMagic {
		return nil, 0, 0, fmt.Errorf("only PE32+ (64-bit) executables are supported (magic=%#x)", magic)
	}

	entryPoint := binary.LittleEndian.Uint32(peData[optOff+16 : optOff+20])
	sectionAlign := binary.LittleEndian.Uint32(peData[optOff+32 : optOff+36])
	fileAlign := binary.LittleEndian.Uint32(peData[optOff+36 : optOff+40])
	oldSizeOfHeaders := binary.LittleEndian.Uint32(peData[optOff+60 : optOff+64])
	numRvaAndSizes := binary.LittleEndian.Uint32(peData[optOff+108 : optOff+112])

	if fileAlign < 512 || fileAlign > 65536 || fileAlign&(fileAlign-1) != 0 {
		return nil, 0, 0, fmt.Errorf("invalid PE FileAlignment %#x", fileAlign)
	}
	if sectionAlign < fileAlign || sectionAlign&(sectionAlign-1) != 0 {
		return nil, 0, 0, fmt.Errorf("invalid PE SectionAlignment %#x", sectionAlign)
	}

	secTableOff := optOff + uint32(sizeOptHdr)
	secTableEnd := secTableOff + uint32(numSections)*sectionHeaderSize
	if int64(secTableEnd) > int64(len(peData)) {
		return nil, 0, 0, errors.New("PE section table exceeds file size")
	}

	var minRawOffset uint32
	var minVirtualAddr uint32
	for i := uint16(0); i < numSections; i++ {
		sOff := secTableOff + uint32(i)*sectionHeaderSize
		vaddr := binary.LittleEndian.Uint32(peData[sOff+12 : sOff+16])
		rawPtr := binary.LittleEndian.Uint32(peData[sOff+20 : sOff+24])
		if minVirtualAddr == 0 || (vaddr != 0 && vaddr < minVirtualAddr) {
			minVirtualAddr = vaddr
		}
		if rawPtr != 0 && (minRawOffset == 0 || rawPtr < minRawOffset) {
			minRawOffset = rawPtr
		}
	}
	oldRawBase := minRawOffset
	if oldRawBase == 0 {
		oldRawBase = oldSizeOfHeaders
	}
	if int64(oldRawBase) > int64(len(peData)) {
		return nil, 0, 0, fmt.Errorf("PE raw section base %#x exceeds file size", oldRawBase)
	}

	peOffset := alignUp32(uint32(len(headerStub)), 8)
	ntAndSectionsLen := peSignatureSize + coffFileHeaderSize + uint32(sizeOptHdr) + uint32(numSections)*sectionHeaderSize
	newSizeOfHeaders := alignUp32(peOffset+ntAndSectionsLen, fileAlign)
	if minVirtualAddr != 0 && newSizeOfHeaders > minVirtualAddr {
		over := newSizeOfHeaders - minVirtualAddr
		if peOffset+ntAndSectionsLen > minVirtualAddr {
			over = peOffset + ntAndSectionsLen - minVirtualAddr
		}
		return nil, 0, 0, fmt.Errorf("APE header stub (%d bytes) + PE headers (%d bytes) -> SizeOfHeaders %#x exceeds Windows PE first-section VirtualAddress %#x (%d bytes over budget; reduce bundled targets, omit --bios, or omit Windows)",
			len(headerStub), ntAndSectionsLen, newSizeOfHeaders, minVirtualAddr, over)
	}
	if entryPoint != 0 && newSizeOfHeaders > entryPoint {
		return nil, 0, 0, fmt.Errorf("relocated PE SizeOfHeaders %#x exceeds AddressOfEntryPoint %#x", newSizeOfHeaders, entryPoint)
	}

	newRawBase := newSizeOfHeaders
	if newRawBase < oldRawBase {
		newRawBase = oldRawBase
	}
	rawDelta := newRawBase - oldRawBase

	rawTail := peData[oldRawBase:]
	out := make([]byte, int(newRawBase)+len(rawTail))

	// 1. Write APE polyglot DOS stub and e_lfanew.
	copy(out[:len(headerStub)], headerStub)
	binary.LittleEndian.PutUint32(out[0x3C:0x40], peOffset)

	// 2. Copy NT headers + section headers to peOffset.
	copy(out[peOffset:peOffset+ntAndSectionsLen], peData[oldPEOffset:oldPEOffset+ntAndSectionsLen])

	// 3. Copy unmodified raw section data to newRawBase.
	copy(out[newRawBase:], rawTail)

	// 4. Patch COFF, OptionalHeader, and SectionHeader file offsets.
	newCoffOff := peOffset + peSignatureSize
	newOptOff := newCoffOff + coffFileHeaderSize
	newSecTableOff := newOptOff + uint32(sizeOptHdr)

	if ptrSymTab >= oldRawBase && ptrSymTab != 0 {
		binary.LittleEndian.PutUint32(out[newCoffOff+8:newCoffOff+12], ptrSymTab+rawDelta)
	}
	binary.LittleEndian.PutUint32(out[newOptOff+60:newOptOff+64], newSizeOfHeaders)

	for i := uint16(0); i < numSections; i++ {
		sOff := newSecTableOff + uint32(i)*sectionHeaderSize
		for _, fieldOff := range [3]uint32{20, 24, 28} { // PointerToRawData, PointerToRelocations, PointerToLinenumbers
			val := binary.LittleEndian.Uint32(out[sOff+fieldOff : sOff+fieldOff+4])
			if val != 0 && val >= oldRawBase {
				binary.LittleEndian.PutUint32(out[sOff+fieldOff:sOff+fieldOff+4], val+rawDelta)
			}
		}
	}

	// 5. Patch DataDirectories that store raw file offsets.
	dataDirOff := newOptOff + 112
	if numRvaAndSizes > dataDirSecurityIndex && uint32(sizeOptHdr) >= 112+(dataDirSecurityIndex+1)*8 {
		secDirPos := dataDirOff + dataDirSecurityIndex*8
		secFileOff := binary.LittleEndian.Uint32(out[secDirPos : secDirPos+4])
		secSize := binary.LittleEndian.Uint32(out[secDirPos+4 : secDirPos+8])
		if secFileOff != 0 && secSize != 0 && secFileOff >= oldRawBase {
			binary.LittleEndian.PutUint32(out[secDirPos:secDirPos+4], secFileOff+rawDelta)
		}
	}
	if numRvaAndSizes > dataDirDebugIndex && uint32(sizeOptHdr) >= 112+(dataDirDebugIndex+1)*8 {
		dbgDirPos := dataDirOff + dataDirDebugIndex*8
		dbgRVA := binary.LittleEndian.Uint32(out[dbgDirPos : dbgDirPos+4])
		dbgSize := binary.LittleEndian.Uint32(out[dbgDirPos+4 : dbgDirPos+8])
		if dbgRVA != 0 && dbgSize >= debugDirectorySize {
			if dbgFileOff, ok := rvaToFileOffset(out, newSecTableOff, numSections, dbgRVA); ok {
				count := dbgSize / debugDirectorySize
				for i := uint32(0); i < count; i++ {
					entryOff := int64(dbgFileOff) + int64(i)*debugDirectorySize
					if entryOff < 0 || entryOff+debugDirectorySize > int64(len(out)) {
						break
					}
					ptrRaw := binary.LittleEndian.Uint32(out[entryOff+24 : entryOff+28])
					if ptrRaw != 0 && ptrRaw >= oldRawBase {
						binary.LittleEndian.PutUint32(out[entryOff+24:entryOff+28], ptrRaw+rawDelta)
					}
				}
			}
		}
	}

	// 6. Compute standard Windows PE checksum.
	updatePEChecksum(out, peOffset)

	if err := validatePE(out); err != nil {
		return nil, 0, 0, err
	}
	return out, peOffset, newRawBase, nil
}

func rvaToFileOffset(img []byte, secTableOff uint32, numSections uint16, rva uint32) (uint32, bool) {
	for i := uint16(0); i < numSections; i++ {
		sOff := secTableOff + uint32(i)*sectionHeaderSize
		vsize := binary.LittleEndian.Uint32(img[sOff+8 : sOff+12])
		vaddr := binary.LittleEndian.Uint32(img[sOff+12 : sOff+16])
		rawSize := binary.LittleEndian.Uint32(img[sOff+16 : sOff+20])
		rawPtr := binary.LittleEndian.Uint32(img[sOff+20 : sOff+24])
		span := vsize
		if rawSize > span {
			span = rawSize
		}
		if rva >= vaddr && uint64(rva) < uint64(vaddr)+uint64(span) {
			off := uint64(rawPtr) + uint64(rva-vaddr)
			if off > uint64(len(img)) {
				return 0, false
			}
			return uint32(off), true
		}
	}
	return 0, false
}

// computePEChecksum computes the standard Windows PE additive 16-bit fold + file-length checksum.
func computePEChecksum(img []byte, checksumOff int) uint32 {
	var sum uint64
	n := len(img)
	for i := 0; i+1 < n; i += 2 {
		if i == checksumOff || i == checksumOff+2 {
			continue
		}
		sum += uint64(binary.LittleEndian.Uint16(img[i : i+2]))
	}
	if n&1 != 0 {
		sum += uint64(img[n-1])
	}
	for sum > 0xFFFF {
		sum = (sum & 0xFFFF) + (sum >> 16)
	}
	sum += uint64(n)
	return uint32(sum)
}

// updatePEChecksum writes the standard Windows PE additive 16-bit fold + file-length checksum.
func updatePEChecksum(img []byte, peOffset uint32) {
	checksumOff := int64(peOffset) + peSignatureSize + coffFileHeaderSize + 64
	if checksumOff < 0 || checksumOff+4 > int64(len(img)) {
		return
	}
	off := int(checksumOff)
	binary.LittleEndian.PutUint32(img[off:off+4], computePEChecksum(img, off))
}

// verifyPEChecksum verifies the stored PE OptionalHeader CheckSum matches img.
func verifyPEChecksum(img []byte, peOffset uint32) error {
	checksumOff := int64(peOffset) + peSignatureSize + coffFileHeaderSize + 64
	if checksumOff < 0 || checksumOff+4 > int64(len(img)) {
		return fmt.Errorf("PE checksum offset %#x out of bounds (%d)", checksumOff, len(img))
	}
	off := int(checksumOff)
	stored := binary.LittleEndian.Uint32(img[off : off+4])
	if stored == 0 {
		return nil
	}
	want := computePEChecksum(img, off)
	if stored != want {
		return fmt.Errorf("PE checksum mismatch (stored=%#08x, computed=%#08x)", stored, want)
	}
	return nil
}

func validatePE(img []byte) error {
	f, err := pe.NewFile(bytes.NewReader(img))
	if err != nil {
		return err
	}
	defer f.Close()
	opt, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	if !ok {
		return errors.New("PE is not PE32+")
	}
	if len(f.Sections) == 0 {
		return errors.New("PE has no sections")
	}
	if opt.SizeOfHeaders > opt.AddressOfEntryPoint && opt.AddressOfEntryPoint != 0 {
		return fmt.Errorf("PE SizeOfHeaders (%#x) > AddressOfEntryPoint (%#x)", opt.SizeOfHeaders, opt.AddressOfEntryPoint)
	}
	for _, s := range f.Sections {
		if s.Size > 0 && int64(s.Offset)+int64(s.Size) > int64(len(img)) {
			return fmt.Errorf("PE section %q (%#x+%#x) overflows image (%#x)", s.Name, s.Offset, s.Size, len(img))
		}
	}
	return nil
}

func alignUp32(v, align uint32) uint32 {
	if align == 0 {
		return v
	}
	return (v + align - 1) &^ (align - 1)
}
