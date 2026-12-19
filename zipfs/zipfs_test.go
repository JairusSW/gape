// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 Jairus Tanaka <me@jairus.dev>

package zipfs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/JairusSW/go-ape/ape"
)

func TestOpenPathReadsEmbeddedAssets(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "assets.com")
	_, err := ape.PackToFile(outPath, []ape.Payload{
		{OS: "linux", Arch: "amd64", Data: []byte("\x7fELF-fake")},
	}, ape.Options{
		ExtraAssets: []ape.Asset{
			{Path: "data/greeting.txt", Data: []byte("hello from /zip")},
		},
	})
	if err != nil {
		t.Fatalf("PackToFile: %v", err)
	}

	zfs, err := OpenPath(outPath)
	if err != nil {
		t.Fatalf("OpenPath: %v", err)
	}
	defer zfs.Close()

	got, err := fs.ReadFile(zfs, "data/greeting.txt")
	if err != nil {
		t.Fatalf("fs.ReadFile: %v", err)
	}
	if string(got) != "hello from /zip" {
		t.Fatalf("got %q, want %q", got, "hello from /zip")
	}

	gotDirect, err := zfs.ReadFile("data/greeting.txt")
	if err != nil || string(gotDirect) != "hello from /zip" {
		t.Fatalf("zfs.ReadFile = %q, %v", gotDirect, err)
	}

	info, err := zfs.Stat("data/greeting.txt")
	if err != nil || info.Size() != int64(len("hello from /zip")) {
		t.Fatalf("zfs.Stat = %v, %v", info, err)
	}

	entries, err := zfs.ReadDir("data")
	if err != nil || len(entries) != 1 || entries[0].Name() != "greeting.txt" {
		t.Fatalf("zfs.ReadDir(data) = %v, %v", entries, err)
	}

	// Closing multiple times must be idempotent.
	if err := zfs.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := zfs.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

func TestNilAndZeroFSReturnErrClosed(t *testing.T) {
	var nilFS *FS
	var zeroFS FS
	for _, z := range []*FS{nilFS, &zeroFS} {
		if _, err := z.Open("x"); !errors.Is(err, fs.ErrClosed) {
			t.Fatalf("Open: got %v, want fs.ErrClosed", err)
		}
		if _, err := z.ReadFile("x"); !errors.Is(err, fs.ErrClosed) {
			t.Fatalf("ReadFile: got %v, want fs.ErrClosed", err)
		}
		if _, err := z.ReadDir("."); !errors.Is(err, fs.ErrClosed) {
			t.Fatalf("ReadDir: got %v, want fs.ErrClosed", err)
		}
		if _, err := z.Stat("x"); !errors.Is(err, fs.ErrClosed) {
			t.Fatalf("Stat: got %v, want fs.ErrClosed", err)
		}
		if err := z.Close(); err != nil {
			t.Fatalf("Close: got %v, want nil", err)
		}
	}
}

func TestSameExecutablePathSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks require elevated privileges on Windows")
	}
	td := t.TempDir()
	realFile := filepath.Join(td, "real.bin")
	if err := os.WriteFile(realFile, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	linkFile := filepath.Join(td, "link.bin")
	if err := os.Symlink(realFile, linkFile); err != nil {
		t.Fatal(err)
	}
	if !sameExecutablePath(linkFile, realFile) {
		t.Fatalf("expected sameExecutablePath(%q, %q) to be true", linkFile, realFile)
	}
}
