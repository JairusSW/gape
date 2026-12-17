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
	"strings"
)

const (
	decimalFieldWidth = 9 // up to 999,999,999 bytes (~1 GiB)
	loaderLenWidth    = 6 // up to 999,999 bytes (~1 MiB)
)

type stubEntry struct {
	os             string
	arch           string
	offset         int64
	length         int64
	rawLength      int64
	compression    Compression
	hash16         string
	hasLoader      bool
	loaderOffset   int64
	loaderSize     int64
	dictOffset     int64
	dictSize       int64
	dictRawSize    int64
	dictCompressed bool
}

type stubConfig struct {
	heredocTag   string
	hasWindowsPE bool
	windowsArch  string
	enableBIOS   bool
	biosCode     []byte
	biosMessage  string
	compression    Compression
	controlFlags   bool
	autoAssimilate bool
	entries        []stubEntry
}

func makeStubEntries(prepared []preparedUnixPayload) []stubEntry {
	entries := make([]stubEntry, len(prepared))
	for i, p := range prepared {
		h := p.rawSHA256
		if len(h) > 16 {
			h = h[:16]
		}
		entries[i] = stubEntry{
			os:             p.os,
			arch:           p.arch,
			offset:         p.fileOffset,
			length:         int64(len(p.storedData)),
			rawLength:      p.uncompressedSize,
			compression:    p.compression,
			hash16:         h,
			hasLoader:      p.hasLoader,
			loaderOffset:   p.loaderOffset,
			loaderSize:     p.loaderSize,
			dictOffset:     p.dictOffset,
			dictSize:       p.dictSize,
			dictRawSize:    p.dictRawSize,
			dictCompressed: p.dictCompressed,
		}
	}
	return entries
}

// formatFixedDecimalW formats n right-padded with spaces to width bytes.
// Right-padding avoids leading zeros, which POSIX $((...)) interprets as octal.
func formatFixedDecimalW(n int64, width int) (string, error) {
	s := fmt.Sprintf("%d", n)
	if len(s) > width {
		return "", fmt.Errorf("value %d exceeds %d-digit stub field width", n, width)
	}
	return s + strings.Repeat(" ", width-len(s)), nil
}

func compCode(c Compression) int {
	switch c {
	case CompressionNone, "":
		return 0
	case CompressionGzip:
		return 1
	case CompressionZstd:
		return 2
	default:
		return 1
	}
}

func loaderTargetCode(osName, arch string) string {
	switch osName + "/" + arch {
	case "darwin/arm64":
		return "da"
	case "darwin/amd64":
		return "dx"
	case "linux/arm64":
		return "la"
	case "linux/amd64":
		return "lx"
	case "freebsd/arm64":
		return "fa"
	case "freebsd/amd64":
		return "fx"
	default:
		return ""
	}
}

func unamePattern(osName, arch string, darwinRosettaFallback bool) string {
	switch osName {
	case "darwin":
		switch arch {
		case "arm64":
			return `"Darwin arm64"|"Darwin arm64e"`
		case "amd64":
			if darwinRosettaFallback {
				return `"Darwin x86_64"|"Darwin arm64"|"Darwin arm64e"`
			}
			return `"Darwin x86_64"`
		}
	case "linux":
		switch arch {
		case "amd64":
			return `"Linux x86_64"|"Linux amd64"`
		case "arm64":
			return `"Linux aarch64"|"Linux arm64"`
		case "riscv64":
			return `"Linux riscv64"`
		case "386":
			return `"Linux i686"|"Linux i386"`
		}
	case "freebsd":
		switch arch {
		case "amd64":
			return `"FreeBSD amd64"|"FreeBSD x86_64"`
		case "arm64":
			return `"FreeBSD arm64"|"FreeBSD aarch64"`
		case "riscv64":
			return `"FreeBSD riscv64"`
		case "386":
			return `"FreeBSD i386"`
		}
	case "openbsd":
		switch arch {
		case "amd64":
			return `"OpenBSD amd64"`
		case "arm64":
			return `"OpenBSD arm64"`
		case "riscv64":
			return `"OpenBSD riscv64"`
		case "386":
			return `"OpenBSD i386"`
		}
	case "netbsd":
		switch arch {
		case "amd64":
			return `"NetBSD amd64"`
		case "arm64":
			return `"NetBSD evbarm"|"NetBSD arm64"`
		case "386":
			return `"NetBSD i386"`
		}
	}
	return fmt.Sprintf("%q", osName+" "+arch)
}

// renderStub builds the polyglot DOS header + optional BIOS MBR + POSIX /bin/sh APE bootstrapper.
//
// Byte layout:
//
//	0x00..0x3B (60 bytes): printable ASCII with zero NULs:
//	  MZqHpF='Go Actually Portable' <<'<heredocTag>'\n
//	0x3C..0x3F (4 bytes): e_lfanew placeholder (safely inside heredoc)
//	0x40..0x1FF (optional, when BIOS enabled): 16-bit x86 real-mode MBR + 0x55 0xAA
//	<after DOS/MBR>: \n<heredocTag>\n#'"\n + #z: native loader table + minimal-fork POSIX bootstrapper
//
// Compactness matters because peOffset + NT headers + section headers must stay
// within SizeOfHeaders <= 0x1000 (first PE section VirtualAddress).
func renderStub(cfg stubConfig) ([]byte, error) {
	var prefixBuf bytes.Buffer

	// 1. Exact 60-byte prefix (0x00..0x3B) with ZERO NUL bytes.
	prefix := "MZqHpF='"
	suffix := "' <<'" + cfg.heredocTag + "'\n"
	padLen := 60 - len(prefix) - len(suffix)
	if padLen < 0 {
		return nil, fmt.Errorf("heredoc tag %q too long for DOS header", cfg.heredocTag)
	}
	banner := "Go Actually Portable"
	if len(banner) > padLen {
		banner = banner[:padLen]
	}
	prefixBuf.WriteString(prefix)
	prefixBuf.WriteString(banner)
	prefixBuf.WriteString(strings.Repeat(" ", padLen-len(banner)))
	prefixBuf.WriteString(suffix)
	if prefixBuf.Len() != 60 {
		return nil, fmt.Errorf("internal error: DOS prefix length = %d, want 60", prefixBuf.Len())
	}

	var b bytes.Buffer
	if cfg.enableBIOS {
		msg := cfg.biosMessage
		if msg == "" {
			msg = formatDefaultBIOSMessage(cfg)
		}
		sector, err := buildBIOSSector(prefixBuf.Bytes(), cfg.heredocTag, cfg.biosCode, msg)
		if err != nil {
			return nil, err
		}
		b.Write(sector)
	} else {
		b.Write(prefixBuf.Bytes())
		b.Write([]byte{0, 0, 0, 0})
	}

	// 2. Close heredoc + classic APE MZ stub terminator.
	b.WriteString("\n" + cfg.heredocTag + "\n#'\"\n")

	// 3. Compact fixed-width #z: metadata table scanned in O(1) by native fast-loaders (ignored by /bin/sh).
	// Format: #z:<2char> <off:8x><len:8x><raw:8x><comp:1d><doff:8x><dlen:8x><draw:8x><df:1d><hash16>
	for _, e := range cfg.entries {
		code := loaderTargetCode(e.os, e.arch)
		if code == "" {
			continue
		}
		if e.offset > 0xFFFFFFFF || e.length > 0xFFFFFFFF || e.rawLength > 0xFFFFFFFF ||
			e.dictOffset > 0xFFFFFFFF || e.dictSize > 0xFFFFFFFF || e.dictRawSize > 0xFFFFFFFF {
			return nil, fmt.Errorf("ape: entry %s/%s exceeds 4 GiB header field limit", e.os, e.arch)
		}
		df := 0
		if e.dictCompressed {
			df = 1
		}
		fmt.Fprintf(&b, "#z:%s %08x%08x%08x%d%08x%08x%08x%d%s\n",
			code, e.offset, e.length, e.rawLength, compCode(e.compression),
			e.dictOffset, e.dictSize, e.dictRawSize, df, e.hash16)
	}

	// 4. Zero-fork fast path: resolve self path ($s) & cache dir ($c) and immediately exec
	// the shared native fast-loader ($L = $c/.gape-ldr-1) without even forking `uname`.
	// Omitted for pure gzip builds so cold gzip binaries never hit exec-then-125 when a
	// shared loader is already installed on the host.
	b.WriteString("s=$0\ncase $s in */*);; *) s=$(command -v -- \"$s\" 2>/dev/null)||s=./$s;; esac\n")
	b.WriteString("c=${GAPE_CACHE_DIR:-}\n")
	b.WriteString("[ -n \"$c\" ]||{ [ -n \"${XDG_CACHE_HOME:-}\" ]&&c=$XDG_CACHE_HOME/gape||c=${HOME:+$HOME/.cache/gape};}\n")
	if cfg.controlFlags {
		b.WriteString("f=${GAPE_PASSTHROUGH:+x}${1:-}\n")
	}
	if cfg.compression != CompressionGzip {
		fmt.Fprintf(&b, "L=$c/.gape-ldr-%s\n", LoaderVersion)
		if cfg.autoAssimilate {
			autoFast := `[ -z "${GAPE_NO_ASSIMILATE:-}" ]&&[ -w "$s" ]&&{ a="$s.gape.$$";"$L" --gape-assimilate "$s" "$a" 2>/dev/null&&mv -f "$a" "$s" 2>/dev/null&&exec "$s" "$@";rm -f "$a" 2>/dev/null;};`
			if cfg.controlFlags {
				fmt.Fprintf(&b, "if [ -n \"$c\" ]&&[ -x \"$L\" ];then case $f in --assimilate|--gape-info);; *) %sexec \"$L\" --gape-run \"$s\" \"$0\" \"$c\" \"$@\";; esac;fi\n", autoFast)
			} else {
				fmt.Fprintf(&b, "if [ -n \"$c\" ]&&[ -x \"$L\" ];then %sexec \"$L\" --gape-run \"$s\" \"$0\" \"$c\" \"$@\";fi\n", autoFast)
			}
		} else if cfg.controlFlags {
			b.WriteString("if [ -n \"$c\" ]&&[ -x \"$L\" ];then case $f in --assimilate|--gape-info);; *) exec \"$L\" --gape-run \"$s\" \"$0\" \"$c\" \"$@\";; esac;fi\n")
		} else {
			b.WriteString("[ -n \"$c\" ]&&[ -x \"$L\" ]&&exec \"$L\" --gape-run \"$s\" \"$0\" \"$c\" \"$@\"\n")
		}
	}

	// 5. First-run / control-flag path: single `uname -sm` fork.
	b.WriteString("um=$(uname -sm 2>/dev/null)\n")
	if cfg.controlFlags {
		list := stubTargetList(cfg)
		fmt.Fprintf(&b, "[ \"$f\" = --gape-info ]&&{ printf 'format=%s host=%%s targets=%s\\n' \"$um\";exit 0;}\n", FormatVersion, strings.Join(list, ","))
	}

	hasDarwinAMD64 := false
	hasDarwinARM64 := false
	darwinBothZstd := false
	hasAnyLoader := false
	hasNonZstd := false
	var darwinAMD64Zstd, darwinARM64Zstd bool
	for _, e := range cfg.entries {
		if e.os == "darwin" && e.arch == "amd64" {
			hasDarwinAMD64 = true
			darwinAMD64Zstd = (e.compression == CompressionZstd && e.hasLoader)
		}
		if e.os == "darwin" && e.arch == "arm64" {
			hasDarwinARM64 = true
			darwinARM64Zstd = (e.compression == CompressionZstd && e.hasLoader)
		}
		if e.hasLoader {
			hasAnyLoader = true
		}
		if !(e.compression == CompressionZstd && e.hasLoader) {
			hasNonZstd = true
		}
	}
	darwinBothZstd = darwinAMD64Zstd && darwinARM64Zstd

	b.WriteString("o=;lo=;cz=0\ncase $um in\n")
	emittedDarwinCombined := false
	for _, e := range cfg.entries {
		if e.os == "darwin" && darwinBothZstd {
			if emittedDarwinCombined {
				continue
			}
			emittedDarwinCombined = true
			lOffStr, err := formatFixedDecimalW(e.loaderOffset, decimalFieldWidth)
			if err != nil {
				return nil, err
			}
			lLenStr, err := formatFixedDecimalW(e.loaderSize, loaderLenWidth)
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&b, "\"Darwin arm64\"|\"Darwin arm64e\"|\"Darwin x86_64\")lo=%s;ll=%s;cz=2;;\n", lOffStr, lLenStr)
			continue
		}

		pat := unamePattern(e.os, e.arch, e.os == "darwin" && e.arch == "amd64" && hasDarwinAMD64 && !hasDarwinARM64)
		if e.compression == CompressionZstd && e.hasLoader {
			lOffStr, err := formatFixedDecimalW(e.loaderOffset, decimalFieldWidth)
			if err != nil {
				return nil, err
			}
			lLenStr, err := formatFixedDecimalW(e.loaderSize, loaderLenWidth)
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&b, "%s)lo=%s;ll=%s;cz=2;;\n", pat, lOffStr, lLenStr)
			continue
		}

		offStr, err := formatFixedDecimalW(e.offset, decimalFieldWidth)
		if err != nil {
			return nil, err
		}
		lenStr, err := formatFixedDecimalW(e.length, decimalFieldWidth)
		if err != nil {
			return nil, err
		}
		cc := compCode(e.compression)
		czPart := ""
		if cc != 0 {
			czPart = fmt.Sprintf(";cz=%d", cc)
		}
		if e.hasLoader {
			lOffStr, err := formatFixedDecimalW(e.loaderOffset, decimalFieldWidth)
			if err != nil {
				return nil, err
			}
			lLenStr, err := formatFixedDecimalW(e.loaderSize, loaderLenWidth)
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&b, "%s)o=%s;l=%s;h=%s%s;lo=%s;ll=%s;;\n", pat, offStr, lenStr, e.hash16, czPart, lOffStr, lLenStr)
		} else {
			fmt.Fprintf(&b, "%s)o=%s;l=%s;h=%s%s;;\n", pat, offStr, lenStr, e.hash16, czPart)
		}
	}
	b.WriteString("esac\n")
	b.WriteString("[ -n \"$o$lo\" ]||{ echo \"$0: unsupported $um\" >&2;exit 126;}\n")

	// Fast 4 KiB block-aligned slice reader _d <off> <len> -> stdout.
	b.WriteString("_d(){ q=$(($2/4096));r=$(($2%4096));[ $q -gt 0 ]&&dd if=\"$s\" bs=4096 skip=$(($1/4096)) count=$q;[ $r -gt 0 ]&&dd if=\"$s\" bs=1 skip=$(($1+q*4096)) count=$r;:;}\n")
	if hasNonZstd {
		b.WriteString("_x(){ if [ \"$cz\" = 1 ];then _d \"$o\" \"$l\" 2>/dev/null|gzip -dc>\"$1\";else _d \"$o\" \"$l\" 2>/dev/null>\"$1\";fi&&chmod 755 \"$1\";}\n")
	}

	// Ensure writable cache dir lazily.
	b.WriteString("_m(){ [ -d \"$1\" ]||(umask 077&&mkdir -p \"$1\" 2>/dev/null);[ -w \"$1\" ];}\n")
	b.WriteString("[ -n \"$c\" ]&&_m \"$c\"||{ c=${TMPDIR:-/tmp}/.gape-${UID:-$(id -u 2>/dev/null||echo 0)};_m \"$c\";}||{ echo \"$0: no cache\" >&2;exit 126;}\n")
	fmt.Fprintf(&b, "L=$c/.gape-ldr-%s\n", LoaderVersion)

	// Bootstrap the gzip-compressed shared native fast-loader once per host.
	if hasAnyLoader {
		b.WriteString("if [ -n \"$lo\" ]&&[ ! -x \"$L\" ];then lp=$c/.l.$$;_d \"$lo\" \"$ll\" 2>/dev/null|gzip -dc>\"$lp\"&&chmod 755 \"$lp\"&&mv -f \"$lp\" \"$L\"||rm -f \"$lp\";fi\n")
	}

	// Optional --assimilate and/or --auto-assimilate: replace self in-place with native executable.
	if cfg.controlFlags || cfg.autoAssimilate {
		b.WriteString("_a(){ a=\"$s.gape.$$\";")
		if hasAnyLoader && hasNonZstd {
			b.WriteString("if [ \"$cz\" = 2 ]&&[ -x \"$L\" ];then \"$L\" --gape-assimilate \"$s\" \"$a\";else _x \"$a\";fi")
		} else if hasAnyLoader {
			b.WriteString("\"$L\" --gape-assimilate \"$s\" \"$a\"")
		} else {
			b.WriteString("_x \"$a\"")
		}
		b.WriteString("&&mv -f \"$a\" \"$s\"&&return 0;rm -f \"$a\";return 1;}\n")
		if cfg.controlFlags {
			b.WriteString("[ \"$f\" = --assimilate ]&&{ _a&&exit 0||exit 1;}\n")
		}
		if cfg.autoAssimilate {
			b.WriteString("[ -z \"${GAPE_NO_ASSIMILATE:-}\" ]&&[ -w \"$s\" ]&&_a 2>/dev/null&&exec \"$s\" \"$@\"\n")
		}
	}

	if hasAnyLoader {
		b.WriteString("[ -x \"$L\" ]&&exec \"$L\" --gape-run \"$s\" \"$0\" \"$c\" \"$@\"\n")
	}

	// Pure POSIX shell fallback (only emitted when non-Zstd targets exist).
	if hasNonZstd {
		b.WriteString("_r(){ [ -x \"$1\" ]||{ p=$1.$$;_x \"$p\"&&mv -f \"$p\" \"$1\"||{ rm -f \"$p\";exit 126;};};}\n")
		b.WriteString("if [ -n \"${BASH_VERSION:-}${ZSH_VERSION:-}${KSH_VERSION:-}\" ];then _r \"$c/$h\";exec -a \"$0\" \"$c/$h\" \"$@\";fi\n")
		b.WriteString("b=${0##*/};case $b in ''|.|..)b=bin;;esac;d=$c/$h;[ -d \"$d\" ]||mkdir -p \"$d\" 2>/dev/null;t=$d/$b;_r \"$t\";exec \"$t\" \"$@\"\n")
	}
	b.WriteString("exit 127\n")

	return b.Bytes(), nil
}

func stubTargetList(cfg stubConfig) []string {
	var list []string
	if cfg.hasWindowsPE {
		arch := cfg.windowsArch
		if arch == "" {
			arch = "amd64"
		}
		list = append(list, "windows/"+arch)
	}
	for _, e := range cfg.entries {
		list = append(list, e.os+"/"+e.arch)
	}
	if cfg.enableBIOS {
		list = append(list, "bios/x86")
	}
	return list
}

func formatDefaultBIOSMessage(cfg stubConfig) string {
	targets := stubTargetList(cfg)
	return fmt.Sprintf("Go Actually Portable (%s)\r\nTargets: %s\r\n", FormatVersion, strings.Join(targets, ", "))
}
