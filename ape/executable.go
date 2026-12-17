// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 Jairus Tanaka <me@jairus.dev>

// Package builder compiles Go and TinyGo packages for multiple OS/Arch targets
// in parallel and packs them into a single Actually Portable Executable (APE).
package ape

import (
	"bytes"
	"debug/buildinfo"
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"fmt"
)

// ValidateExecutable checks whether a native executable matches its declared target.
func ValidateExecutable(t Target, data []byte) error {
	if err := ValidateTarget(t); err != nil {
		return err
	}
	recognized, err := checkExecutable(t, data)
	if !recognized {
		return fmt.Errorf("expected a native executable for %s", t)
	}
	return err
}

// checkExecutable also serves the low-level packer, which accepts opaque payloads.
func checkExecutable(t Target, data []byte) (bool, error) {
	r := bytes.NewReader(data)
	switch {
	case bytes.HasPrefix(data, []byte("!<arch>\n")):
		return true, fmt.Errorf("expected an executable for %s, got a library archive", t)
	case bytes.HasPrefix(data, []byte("MZ")):
		f, err := pe.NewFile(r)
		if err != nil {
			return true, fmt.Errorf("invalid PE executable: %w", err)
		}
		arch := map[uint16]string{pe.IMAGE_FILE_MACHINE_AMD64: "amd64", pe.IMAGE_FILE_MACHINE_ARM64: "arm64"}[f.Machine]
		_, pe64 := f.OptionalHeader.(*pe.OptionalHeader64)
		if !pe64 || f.Characteristics&peCharacteristicExe == 0 || f.Characteristics&peCharacteristicDLL != 0 ||
			t.OS != "windows" || arch != t.Arch {
			return true, fmt.Errorf("PE image (machine %#x) is incompatible with %s", f.Machine, t)
		}
	case len(data) >= 52 && bytes.HasPrefix(data, []byte("\x7fELF")):
		f, err := elf.NewFile(r)
		if err != nil {
			return true, fmt.Errorf("invalid ELF executable: %w", err)
		}
		arch := map[elf.Machine]string{elf.EM_X86_64: "amd64", elf.EM_386: "386", elf.EM_AARCH64: "arm64",
			elf.EM_ARM: "arm", elf.EM_PPC64: "ppc64", elf.EM_RISCV: "riscv64", elf.EM_S390: "s390x",
			elf.EM_LOONGARCH: "loong64"}[f.Machine]
		if arch == "ppc64" && f.Data == elf.ELFDATA2LSB {
			arch = "ppc64le"
		}
		expectedOS := map[elf.OSABI]string{elf.ELFOSABI_LINUX: "linux", elf.ELFOSABI_FREEBSD: "freebsd",
			elf.ELFOSABI_OPENBSD: "openbsd", elf.ELFOSABI_NETBSD: "netbsd"}[f.OSABI]
		if info, err := buildinfo.Read(r); err == nil {
			for _, setting := range info.Settings {
				if setting.Key == "GOOS" && setting.Value != "" {
					expectedOS = setting.Value
				}
			}
		}
		switch t.OS {
		case "linux", "freebsd", "netbsd", "openbsd":
			if (expectedOS == "" || expectedOS == t.OS) && arch == t.Arch && (f.Type == elf.ET_EXEC || f.Type == elf.ET_DYN) {
				return true, nil
			}
		}
		return true, fmt.Errorf("ELF image (machine %s, OS ABI %s) is incompatible with %s", f.Machine, f.OSABI, t)
	case len(data) >= 28 && (bytes.HasPrefix(data, []byte("\xcf\xfa\xed\xfe")) ||
		bytes.HasPrefix(data, []byte("\xfe\xed\xfa\xcf")) || bytes.HasPrefix(data, []byte("\xca\xfe\xba\xbe"))):
		matches := func(f *macho.File) bool {
			cpu := map[string]macho.Cpu{"arm64": macho.CpuArm64, "amd64": macho.CpuAmd64}[t.Arch]
			return t.OS == "darwin" && cpu == f.Cpu && f.Type == macho.TypeExec
		}
		if fat, err := macho.NewFatFile(r); err == nil {
			for _, arch := range fat.Arches {
				if matches(arch.File) {
					return true, nil
				}
			}
			return true, fmt.Errorf("universal Mach-O has no executable for %s", t)
		}
		f, err := macho.NewFile(r)
		if err != nil {
			return true, fmt.Errorf("invalid Mach-O executable: %w", err)
		}
		if !matches(f) {
			return true, fmt.Errorf("Mach-O image (CPU %s) is incompatible with %s", f.Cpu, t)
		}
	default:
		return false, nil
	}
	return true, nil
}
