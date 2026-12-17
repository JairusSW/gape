// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 Jairus Tanaka <me@jairus.dev>

package zipfs

import (
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/JairusSW/gape/ape"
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
}
