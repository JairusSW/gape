// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 gape authors and contributors

package ape

import (
	"bytes"
	"fmt"
)

const (
	// biosSectorSize is the IBM PC BIOS Master Boot Record sector size (512 bytes).
	biosSectorSize = 512
	// biosEntryOffset is the jump target of the MZqHpF real-mode instruction sequence:
	//   0x00: 4D 5A       dec bp; pop dx
	//   0x02: 71 48       jno +0x48  -> 0x04 + 0x48 = 0x4C
	//   0x04: 70 46       jo  +0x46  -> 0x06 + 0x46 = 0x4C
	biosEntryOffset = 0x4C
	// biosSigOffset is the offset of the 0x55 0xAA BIOS boot signature.
	biosSigOffset = 0x1FE
	// biosMaxCodeLen is the maximum custom real-mode boot payload size in sector 0.
	biosMaxCodeLen = biosSigOffset - biosEntryOffset
)

// defaultBIOSBootCode is a 16-bit x86 real-mode MBR bootloader assembled for
// load address 0x0000:0x7C4C (offset 0x4C inside sector 0 at 0x7C00).
// It canonicalizes CS:IP to 0x0000:0x7C5E, initializes DS/ES/SS/SP, prints the
// NUL-terminated message at offset 0x71 (0x7C71) via BIOS int 0x10 teletype,
// and halts cleanly.
var defaultBIOSBootCode = []byte{
	// 0x4C (0x7C4C):
	0xFA,                   // cli
	0x31, 0xC0,             // xor ax, ax
	0x8E, 0xD8,             // mov ds, ax
	0x8E, 0xC0,             // mov es, ax
	0x8E, 0xD0,             // mov ss, ax
	0xBC, 0x00, 0x7C,       // mov sp, 0x7C00
	0xFB,                   // sti
	0xEA, 0x5E, 0x7C, 0x00, 0x00, // jmp far 0x0000:0x7C5E
	// 0x5E (0x7C5E):
	0xBE, 0x71, 0x7C,       // mov si, 0x7C71 (message offset 0x71)
	// 0x61 (.loop):
	0xAC,                   // lodsb
	0x08, 0xC0,             // or al, al
	0x74, 0x08,             // jz .halt (+8 -> 0x6E)
	0xB4, 0x0E,             // mov ah, 0x0E (BIOS teletype)
	0x31, 0xDB,             // xor bx, bx
	0xCD, 0x10,             // int 0x10
	0xEB, 0xF3,             // jmp .loop (-13 -> 0x61)
	// 0x6E (.halt):
	0xF4,                   // hlt
	0xEB, 0xFD,             // jmp .halt (-3 -> 0x6E)
	// 0x71: message begins here.
}

// buildBIOSSector creates a 512-byte bootable IBM PC BIOS Master Boot Record
// that preserves the 60-byte polyglot DOS/POSIX prefix at [0x00..0x3B] and the
// 4-byte e_lfanew slot at [0x3C..0x3F].
func buildBIOSSector(dosPrefix60 []byte, heredocTag string, customCode []byte, message string) ([]byte, error) {
	if len(dosPrefix60) != 60 {
		return nil, fmt.Errorf("bios: DOS prefix must be 60 bytes, got %d", len(dosPrefix60))
	}
	sector := make([]byte, biosSectorSize)
	copy(sector[:60], dosPrefix60)
	// [0x3C..0x3F]: e_lfanew placeholder (zeroes until patched by relocatePE).
	// [0x40..0x4B]: NOP sled padding.
	for i := 0x40; i < biosEntryOffset; i++ {
		sector[i] = 0x90
	}

	if len(customCode) > 0 {
		code := customCode
		if len(code) == biosSectorSize && code[biosSigOffset] == 0x55 && code[biosSigOffset+1] == 0xAA {
			// Accept a full 512-byte boot sector and extract its [0x4C..0x1FE) body.
			code = code[biosEntryOffset:biosSigOffset]
		}
		if len(code) > biosMaxCodeLen {
			return nil, fmt.Errorf("bios: custom boot code (%d bytes) exceeds MBR capacity (%d bytes)", len(code), biosMaxCodeLen)
		}
		copy(sector[biosEntryOffset:], code)
	} else {
		copy(sector[biosEntryOffset:], defaultBIOSBootCode)
		msgOff := biosEntryOffset + len(defaultBIOSBootCode)
		if message == "" {
			message = "Go Actually Portable (" + FormatVersion + ")\r\n"
		}
		maxMsg := biosSigOffset - msgOff - 1 // reserve NUL terminator
		if len(message) > maxMsg {
			message = message[:maxMsg]
		}
		copy(sector[msgOff:], message)
		sector[msgOff+len(message)] = 0
	}

	sector[biosSigOffset] = 0x55
	sector[biosSigOffset+1] = 0xAA

	// Ensure the binary sector never accidentally contains the shell heredoc terminator.
	if bytes.Contains(sector[0x40:], []byte("\n"+heredocTag+"\n")) {
		return nil, fmt.Errorf("bios: MBR payload collides with heredoc tag %q", heredocTag)
	}
	return sector, nil
}
