// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 gape authors and contributors

package ape

import (
	"archive/zip"
	"bytes"
	"debug/pe"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPackUnixOnlyAndVerify(t *testing.T) {
	p1 := Payload{OS: "linux", Arch: "amd64", Data: []byte("\x7fELF-fake-linux-amd64-payload")}
	p2 := Payload{OS: "darwin", Arch: "arm64", Data: []byte("\xcf\xfa\xed\xfe-fake-darwin-arm64-payload")}

	for _, comp := range []Compression{CompressionZstd, CompressionGzip, CompressionNone} {
		t.Run("compress_"+string(comp), func(t *testing.T) {
			outPath := filepath.Join(t.TempDir(), "test.com")
			manifest, err := PackToFile(outPath, []Payload{p1, p2}, Options{
				Compression: comp,
				ExtraAssets: []Asset{{Path: "extra/hello.txt", Data: []byte("hi")}},
				Metadata:    map[string]string{"builder": "test"},
			})
			if err != nil {
				t.Fatalf("PackToFile: %v", err)
			}
			if manifest.HasWindowsPE {
				t.Fatal("expected HasWindowsPE=false")
			}
			if len(manifest.Entries) != 2 {
				t.Fatalf("entries = %d, want 2", len(manifest.Entries))
			}

			verified, err := Verify(outPath)
			if err != nil {
				t.Fatalf("Verify: %v", err)
			}
			if verified.Metadata["builder"] != "test" {
				t.Fatalf("metadata = %#v", verified.Metadata)
			}

			got1, err := Extract(outPath, Target{OS: "linux", Arch: "amd64"})
			if err != nil || !bytes.Equal(got1, p1.Data) {
				t.Fatalf("Extract linux/amd64 = %q, %v", got1, err)
			}
			got2, err := Extract(outPath, Target{OS: "darwin", Arch: "arm64"})
			if err != nil || !bytes.Equal(got2, p2.Data) {
				t.Fatalf("Extract darwin/arm64 = %q, %v", got2, err)
			}

			// Verify zero NUL bytes in DOS prefix [0x00..0x3B].
			raw, err := os.ReadFile(outPath)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.IndexByte(raw[:60], 0) != -1 {
				t.Fatalf("found NUL byte in first 60 bytes: %x", raw[:60])
			}
			if !bytes.HasPrefix(raw, []byte("MZqHpF='")) {
				t.Fatalf("missing MZqHpF=' prefix: %q", raw[:16])
			}

			// Verify valid PKZIP containing extra asset + manifest.
			zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
			if err != nil {
				t.Fatalf("zip.NewReader: %v", err)
			}
			foundExtra := false
			for _, f := range zr.File {
				if f.Name == "extra/hello.txt" {
					foundExtra = true
				}
			}
			if !foundExtra {
				t.Fatal("extra/hello.txt missing from zip overlay")
			}
		})
	}
}

func TestPackErrors(t *testing.T) {
	if _, _, err := Pack(nil, Options{}); err == nil {
		t.Fatal("expected error for empty payloads")
	}
	if _, _, err := Pack([]Payload{{OS: "linux", Arch: "amd64", Data: []byte("a")}, {OS: "linux", Arch: "amd64", Data: []byte("b")}}, Options{}); err == nil {
		t.Fatal("expected error for duplicate targets")
	}
	if _, _, err := Pack([]Payload{{OS: "windows", Arch: "amd64", Data: []byte("not-a-pe")}}, Options{}); err == nil {
		t.Fatal("expected error for invalid Windows PE")
	}
	if _, _, err := Pack([]Payload{{OS: "linux", Arch: "amd64", Data: []byte("a")}}, Options{Compression: "lz4"}); err == nil {
		t.Fatal("expected error for unsupported compression")
	}
}

func TestPackWithRealWindowsPE(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not found")
	}
	dir := t.TempDir()
	src := `package main
import "fmt"
func main() { fmt.Println("pe-ok") }
`
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/petest\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	winExe := filepath.Join(dir, "win.exe")
	cmd := exec.Command("go", "build", "-ldflags=-s -w", "-o", winExe, ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0", "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build windows/amd64: %v\n%s", err, out)
	}
	winBytes, err := os.ReadFile(winExe)
	if err != nil {
		t.Fatal(err)
	}

	outPath := filepath.Join(dir, "app.com")
	manifest, err := PackToFile(outPath, []Payload{
		{OS: "windows", Arch: "amd64", Data: winBytes},
		{OS: "linux", Arch: "amd64", Data: []byte("\x7fELF-linux")},
		{OS: "darwin", Arch: "arm64", Data: []byte("\xcf\xfa\xed\xfe-darwin")},
	}, Options{})
	if err != nil {
		t.Fatalf("PackToFile with real Windows PE: %v", err)
	}
	if !manifest.HasWindowsPE || manifest.PEOffset == 0 || manifest.PESize == 0 {
		t.Fatalf("unexpected PE manifest fields: %+v", manifest)
	}
	if _, err := Verify(outPath); err != nil {
		t.Fatalf("Verify: %v", err)
	}

	// Open the entire .com file directly with Go's debug/pe parser.
	pf, err := pe.Open(outPath)
	if err != nil {
		t.Fatalf("debug/pe.Open(%s): %v", outPath, err)
	}
	defer pf.Close()
	if pf.Machine != pe.IMAGE_FILE_MACHINE_AMD64 {
		t.Fatalf("PE machine = %#x, want AMD64", pf.Machine)
	}

	// Verify --gape-info runs cleanly on Unix with zero stderr.
	if runtime.GOOS != "windows" {
		infoCmd := exec.Command("/bin/sh", outPath, "--gape-info")
		var stdout, stderr bytes.Buffer
		infoCmd.Stdout = &stdout
		infoCmd.Stderr = &stderr
		if err := infoCmd.Run(); err != nil {
			t.Fatalf("--gape-info failed: %v\nstderr=%s", err, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("unexpected stderr from --gape-info: %q", stderr.String())
		}
		if !strings.Contains(stdout.String(), "windows/amd64") || !strings.Contains(stdout.String(), "darwin/arm64") {
			t.Fatalf("unexpected --gape-info output: %q", stdout.String())
		}
	}
}

func TestPackWithBIOSMBRAndAllSevenOSes(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not found")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/biostest\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main(){}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	winExe := filepath.Join(dir, "win.exe")
	cmd := exec.Command("go", "build", "-ldflags=-s -w", "-o", winExe, ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0", "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build windows/amd64: %v\n%s", err, out)
	}
	winBytes, err := os.ReadFile(winExe)
	if err != nil {
		t.Fatal(err)
	}

	outPath := filepath.Join(dir, "all7.com")
	payloads := []Payload{
		{OS: "windows", Arch: "amd64", Data: winBytes},
		{OS: "linux", Arch: "amd64", Data: []byte("\x7fELF-linux-amd64")},
		{OS: "linux", Arch: "arm64", Data: []byte("\x7fELF-linux-arm64")},
		{OS: "darwin", Arch: "amd64", Data: []byte("\xcf\xfa\xed\xfe-darwin-amd64")},
		{OS: "darwin", Arch: "arm64", Data: []byte("\xcf\xfa\xed\xfe-darwin-arm64")},
		{OS: "freebsd", Arch: "amd64", Data: []byte("\x7fELF-freebsd-amd64")},
		{OS: "freebsd", Arch: "arm64", Data: []byte("\x7fELF-freebsd-arm64")},
		{OS: "openbsd", Arch: "amd64", Data: []byte("\x7fELF-openbsd-amd64")},
		{OS: "openbsd", Arch: "arm64", Data: []byte("\x7fELF-openbsd-arm64")},
		{OS: "netbsd", Arch: "amd64", Data: []byte("\x7fELF-netbsd-amd64")},
		{OS: "netbsd", Arch: "arm64", Data: []byte("\x7fELF-netbsd-arm64")},
	}
	manifest, err := PackToFile(outPath, payloads, Options{BIOS: true})
	if err != nil {
		t.Fatalf("PackToFile all 7 OSes + BIOS: %v", err)
	}
	if !manifest.HasWindowsPE || !manifest.HasBIOS {
		t.Fatalf("expected HasWindowsPE && HasBIOS, got %+v", manifest)
	}
	if _, err := Verify(outPath); err != nil {
		t.Fatalf("Verify all 7 OSes + BIOS: %v", err)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if raw[0x1FE] != 0x55 || raw[0x1FF] != 0xAA {
		t.Fatalf("MBR signature = %02x %02x, want 55 AA", raw[0x1FE], raw[0x1FF])
	}
	pf, err := pe.Open(outPath)
	if err != nil {
		t.Fatalf("debug/pe.Open with BIOS MBR: %v", err)
	}
	defer pf.Close()
	if runtime.GOOS != "windows" {
		infoCmd := exec.Command("/bin/sh", outPath, "--gape-info")
		var stdout, stderr bytes.Buffer
		infoCmd.Stdout = &stdout
		infoCmd.Stderr = &stderr
		if err := infoCmd.Run(); err != nil {
			t.Fatalf("--gape-info failed: %v\nstderr=%s", err, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("unexpected stderr with BIOS MBR: %q", stderr.String())
		}
		for _, want := range []string{"windows/amd64", "freebsd/amd64", "openbsd/arm64", "netbsd/amd64", "bios/x86"} {
			if !strings.Contains(stdout.String(), want) {
				t.Fatalf("--gape-info missing %q: %q", want, stdout.String())
			}
		}
	}
}

func TestPackDeterministic(t *testing.T) {
	payloads := []Payload{
		{OS: "linux", Arch: "amd64", Data: bytes.Repeat([]byte("\x7fELF-linux-amd64-code"), 512)},
		{OS: "darwin", Arch: "arm64", Data: bytes.Repeat([]byte("\xcf\xfa\xed\xfe-darwin-arm64-code"), 512)},
		{OS: "linux", Arch: "arm64", Data: bytes.Repeat([]byte("\xcf\xfa\xed\xfe-darwin-arm64-code"), 510)},
	}
	for _, comp := range []Compression{CompressionZstd, CompressionGzip, CompressionNone} {
		t.Run(string(comp), func(t *testing.T) {
			opts := Options{
				Compression: comp,
				ExtraAssets: []Asset{
					{Path: "b/two.txt", Data: []byte("2")},
					{Path: "a/one.txt", Data: []byte("1")},
				},
				Metadata: map[string]string{"v": "1", "a": "2"},
			}
			b1, _, err := Pack(payloads, opts)
			if err != nil {
				t.Fatalf("Pack #1: %v", err)
			}
			b2, _, err := Pack(payloads, opts)
			if err != nil {
				t.Fatalf("Pack #2: %v", err)
			}
			if !bytes.Equal(b1, b2) {
				t.Fatalf("Pack(%s) output is not bit-for-bit deterministic", comp)
			}
		})
	}
}

func TestExtraAssetValidation(t *testing.T) {
	base := []Payload{{OS: "linux", Arch: "amd64", Data: []byte("\x7fELF-test")}}
	badPaths := []string{
		"",
		"/etc/passwd",
		"../escape.txt",
		"a/../b.txt",
		"a/./b.txt",
		`a\b.txt`,
		".gape/manifest.json",
		".gape",
		"a//b.txt",
	}
	for _, p := range badPaths {
		if _, _, err := Pack(base, Options{ExtraAssets: []Asset{{Path: p, Data: []byte("x")}}}); err == nil {
			t.Fatalf("expected error for invalid extra asset path %q", p)
		}
	}
	if _, _, err := Pack(base, Options{ExtraAssets: []Asset{
		{Path: "dup.txt", Data: []byte("1")},
		{Path: "dup.txt", Data: []byte("2")},
	}}); err == nil {
		t.Fatal("expected error for duplicate extra asset path")
	}
}

func TestVerifyDetectsTamperingAndTruncation(t *testing.T) {
	p1 := Payload{OS: "darwin", Arch: "arm64", Data: bytes.Repeat([]byte("shared-arm64-instructions-12345678"), 1024)}
	p2 := Payload{OS: "linux", Arch: "arm64", Data: append([]byte("LIN!"), bytes.Repeat([]byte("shared-arm64-instructions-12345678"), 1020)...)}
	outPath := filepath.Join(t.TempDir(), "delta.com")
	m, err := PackToFile(outPath, []Payload{p1, p2}, Options{Compression: CompressionZstd})
	if err != nil {
		t.Fatalf("PackToFile: %v", err)
	}
	if _, err := Verify(outPath); err != nil {
		t.Fatalf("Verify clean file: %v", err)
	}

	// Verify linux/arm64 actually used darwin/arm64 as Zstd delta dictionary.
	foundDelta := false
	for _, e := range m.Entries {
		if e.OS == "linux" && e.Arch == "arm64" && e.DictSize > 0 && e.DictCompressed {
			foundDelta = true
		}
	}
	if !foundDelta {
		t.Fatalf("expected linux/arm64 to use darwin/arm64 as Zstd delta dictionary: %+v", m.Entries)
	}

	// Flip a byte inside a stored payload and confirm Verify rejects it.
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	tampered := append([]byte(nil), raw...)
	tampered[m.Entries[0].Offset+4] ^= 0xFF
	tamperedPath := filepath.Join(t.TempDir(), "tampered.com")
	if err := os.WriteFile(tamperedPath, tampered, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(tamperedPath); err == nil {
		t.Fatal("expected Verify to reject tampered payload")
	}

	// Truncated file must fail cleanly without panicking.
	truncPath := filepath.Join(t.TempDir(), "trunc.com")
	if err := os.WriteFile(truncPath, raw[:len(raw)/2], 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(truncPath); err == nil {
		t.Fatal("expected Verify to reject truncated APE")
	}

	// Garbage file must fail cleanly.
	garbagePath := filepath.Join(t.TempDir(), "garbage.com")
	if err := os.WriteFile(garbagePath, []byte("not an ape file"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(garbagePath); err == nil {
		t.Fatal("expected Verify to reject garbage file")
	}
}
