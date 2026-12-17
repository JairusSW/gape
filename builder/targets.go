// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 Jairus Tanaka <me@jairus.dev>

// Package builder compiles Go and TinyGo packages for multiple OS/Arch targets
// in parallel and packs them into a single Actually Portable Executable (APE).
package builder

import (
	"fmt"
	"strings"

	"github.com/JairusSW/gape/ape"
)

// AllOSes lists all seven operating systems / bare-metal targets supported by gape
// (matching Cosmopolitan APE's OS support vector).
var AllOSes = []string{
	"windows",
	"darwin",
	"linux",
	"freebsd",
	"netbsd",
	"openbsd",
	"bios",
}

// DefaultOSes lists the default operating systems included by `gape build`.
var DefaultOSes = []string{"windows", "darwin", "linux"}

// DefaultArches lists the default CPU architectures included by `gape build`.
var DefaultArches = []string{"amd64", "arm64"}

// AllArches lists all CPU architectures supported by gape.
var AllArches = []string{"amd64", "arm64", "riscv64", "386", "arm", "ppc64le", "ppc64", "s390x", "loong64"}

// Selection is the resolved set of OS/Arch build targets plus optional BIOS MBR boot support.
type Selection struct {
	Targets []ape.Target
	BIOS    bool
}

// DefaultTargets returns the standard 5-platform APE matrix covering
// Windows (x64 + ARM64 via Prism), Linux (x64 & ARM64), and macOS (Intel & Apple Silicon).
func DefaultTargets() []ape.Target {
	return []ape.Target{
		{OS: "windows", Arch: "amd64"},
		{OS: "linux", Arch: "amd64"},
		{OS: "linux", Arch: "arm64"},
		{OS: "darwin", Arch: "amd64"},
		{OS: "darwin", Arch: "arm64"},
	}
}

// ResolveTargets resolves Cosmopolitan-style --os / --arch selectors or an explicit
// --targets list into a concrete Selection of (OS, Arch) pairs and BIOS MBR flag.
//
// Supported OS names: windows, darwin, linux, freebsd, netbsd, openbsd, bios
// (plus presets: default, unix, all).
// Supported Arch names: amd64, arm64, riscv64, 386 (plus presets: default, all).
func ResolveTargets(osSpec, archSpec, targetsSpec string) (Selection, error) {
	osSpec = strings.TrimSpace(osSpec)
	archSpec = strings.TrimSpace(archSpec)
	targetsSpec = strings.TrimSpace(targetsSpec)

	if targetsSpec != "" && (osSpec != "" || archSpec != "") {
		return Selection{}, fmt.Errorf("cannot combine --targets with --os or --arch")
	}
	if targetsSpec != "" {
		return parseTargetListSelection(targetsSpec)
	}
	if osSpec == "" && archSpec == "" {
		return Selection{Targets: DefaultTargets()}, nil
	}

	oses, err := parseOSList(osSpec)
	if err != nil {
		return Selection{}, err
	}
	arches, err := parseArchList(archSpec)
	if err != nil {
		return Selection{}, err
	}

	var sel Selection
	hasAMD64 := containsString(arches, "amd64")
	for _, osName := range oses {
		if osName == "bios" {
			sel.BIOS = true
			continue
		}
		if osName == "windows" {
			// A single PE32+ image is embedded at byte 0; prefer windows/amd64 when
			// amd64 is selected (runs natively on x64 and via Prism on ARM64 Windows),
			// or windows/arm64 when only arm64 is requested.
			if hasAMD64 {
				sel.Targets = append(sel.Targets, ape.Target{OS: "windows", Arch: "amd64"})
			} else if containsString(arches, "arm64") {
				sel.Targets = append(sel.Targets, ape.Target{OS: "windows", Arch: "arm64"})
			} else {
				return Selection{}, fmt.Errorf("windows requires amd64 or arm64 in --arch (got %s)", strings.Join(arches, ","))
			}
			continue
		}
		addedForOS := 0
		for _, arch := range arches {
			t := ape.Target{OS: osName, Arch: arch}
			if ValidateTarget(t) == nil {
				sel.Targets = append(sel.Targets, t)
				addedForOS++
			}
		}
		if addedForOS == 0 {
			return Selection{}, fmt.Errorf("no supported architectures for OS %q in --arch %s", osName, strings.Join(arches, ","))
		}
	}
	if len(sel.Targets) == 0 && !sel.BIOS {
		return Selection{}, fmt.Errorf("target selection produced no targets")
	}
	return sel, nil
}

// ParseTargetList parses a comma-separated list of os/arch targets (or preset names).
// Supported presets:
//   - "default": windows/amd64, linux/amd64, linux/arm64, darwin/amd64, darwin/arm64
//   - "all":     default + freebsd/amd64, freebsd/arm64, openbsd/amd64, openbsd/arm64, netbsd/amd64, netbsd/arm64, linux/riscv64
//   - "unix":    linux/amd64, linux/arm64, darwin/amd64, darwin/arm64
func ParseTargetList(spec string) ([]ape.Target, error) {
	sel, err := parseTargetListSelection(spec)
	if err != nil {
		return nil, err
	}
	return sel.Targets, nil
}

func parseTargetListSelection(spec string) (Selection, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" || strings.EqualFold(spec, "default") {
		return Selection{Targets: DefaultTargets()}, nil
	}
	switch strings.ToLower(spec) {
	case "unix":
		return Selection{Targets: []ape.Target{
			{OS: "linux", Arch: "amd64"},
			{OS: "linux", Arch: "arm64"},
			{OS: "darwin", Arch: "amd64"},
			{OS: "darwin", Arch: "arm64"},
		}}, nil
	case "all":
		return Selection{
			Targets: append(DefaultTargets(),
				ape.Target{OS: "linux", Arch: "riscv64"},
				ape.Target{OS: "freebsd", Arch: "amd64"},
				ape.Target{OS: "freebsd", Arch: "arm64"},
				ape.Target{OS: "openbsd", Arch: "amd64"},
				ape.Target{OS: "openbsd", Arch: "arm64"},
				ape.Target{OS: "netbsd", Arch: "amd64"},
				ape.Target{OS: "netbsd", Arch: "arm64"},
			),
			BIOS: true,
		}, nil
	}

	parts := strings.Split(spec, ",")
	seen := make(map[ape.Target]bool, len(parts))
	var sel Selection
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		lower := strings.ToLower(part)
		if lower == "bios" || lower == "bios/x86" || lower == "bios/amd64" || lower == "metal" {
			sel.BIOS = true
			continue
		}
		t, err := ape.ParseTarget(part)
		if err != nil {
			return Selection{}, err
		}
		if err := ValidateTarget(t); err != nil {
			return Selection{}, err
		}
		if seen[t] {
			continue
		}
		seen[t] = true
		sel.Targets = append(sel.Targets, t)
	}
	if len(sel.Targets) == 0 && !sel.BIOS {
		return Selection{}, fmt.Errorf("no valid targets in %q", spec)
	}
	return sel, nil
}

func parseOSList(spec string) ([]string, error) {
	if spec == "" || strings.EqualFold(spec, "default") {
		return append([]string(nil), DefaultOSes...), nil
	}
	switch strings.ToLower(spec) {
	case "all":
		return append([]string(nil), AllOSes...), nil
	case "unix":
		return []string{"darwin", "linux", "freebsd", "netbsd", "openbsd"}, nil
	}
	parts := strings.Split(spec, ",")
	seen := map[string]bool{}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		name := strings.ToLower(strings.TrimSpace(p))
		if name == "" {
			continue
		}
		switch name {
		case "macos", "xnu", "osx":
			name = "darwin"
		case "win", "win32", "win64":
			name = "windows"
		case "metal":
			name = "bios"
		}
		if !containsString(AllOSes, name) {
			return nil, fmt.Errorf("unsupported OS %q (supported: %s)", p, strings.Join(AllOSes, ", "))
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no valid OS names in %q", spec)
	}
	return out, nil
}

func parseArchList(spec string) ([]string, error) {
	if spec == "" || strings.EqualFold(spec, "default") {
		return append([]string(nil), DefaultArches...), nil
	}
	if strings.EqualFold(spec, "all") {
		return []string{"amd64", "arm64", "riscv64"}, nil
	}
	parts := strings.Split(spec, ",")
	seen := map[string]bool{}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		name := strings.ToLower(strings.TrimSpace(p))
		if name == "" {
			continue
		}
		switch name {
		case "x86_64", "x64":
			name = "amd64"
		case "aarch64":
			name = "arm64"
		case "x86", "i386", "i686":
			name = "386"
		case "armv7", "armv7l", "armv6", "armv6l", "armhf", "arm32":
			name = "arm"
		case "power64le", "powerpc64le":
			name = "ppc64le"
		case "power64", "powerpc64":
			name = "ppc64"
		case "loongarch64":
			name = "loong64"
		}
		if !containsString(AllArches, name) {
			return nil, fmt.Errorf("unsupported arch %q (supported: %s)", p, strings.Join(AllArches, ", "))
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no valid arch names in %q", spec)
	}
	return out, nil
}

func containsString(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

// ValidateTarget checks whether target is supported by gape's APE format.
func ValidateTarget(t ape.Target) error {
	switch t.OS {
	case "windows":
		if t.Arch == "amd64" || t.Arch == "arm64" {
			return nil
		}
	case "linux":
		switch t.Arch {
		case "amd64", "arm64", "riscv64", "386", "arm", "ppc64le", "ppc64", "s390x", "loong64":
			return nil
		}
	case "darwin":
		if t.Arch == "amd64" || t.Arch == "arm64" {
			return nil
		}
	case "freebsd":
		switch t.Arch {
		case "amd64", "arm64", "riscv64", "386", "arm":
			return nil
		}
	case "openbsd":
		switch t.Arch {
		case "amd64", "arm64", "riscv64", "386", "arm":
			return nil
		}
	case "netbsd":
		switch t.Arch {
		case "amd64", "arm64", "386", "arm":
			return nil
		}
	}
	return fmt.Errorf("unsupported APE target %s", t)
}
