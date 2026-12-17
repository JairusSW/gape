// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 Jairus Tanaka <me@jairus.dev>

package gape_test

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/JairusSW/gape"
)

func TestRootAPIEndToEndChdirSpacesAndConcurrency(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not found")
	}

	dir := t.TempDir()
	src := `package main

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/JairusSW/gape/zipfs"
)

func main() {
	// Change working directory before calling zipfs.Open() to verify Chdir immunity.
	if err := os.Chdir(os.TempDir()); err != nil {
		fmt.Fprintf(os.Stderr, "chdir: %v\n", err)
		os.Exit(2)
	}
	zfs, err := zipfs.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "zipfs.Open: %v\n", err)
		os.Exit(3)
	}
	defer zfs.Close()
	data, err := fs.ReadFile(zfs, "assets/msg.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ReadFile: %v\n", err)
		os.Exit(4)
	}
	fmt.Printf("msg=%s args=%v\n", string(data), os.Args[1:])
}
`
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	goMod := fmt.Sprintf("module example.com/rootapitest\n\ngo 1.22\n\nrequire github.com/JairusSW/gape v0.0.0\n\nreplace github.com/JairusSW/gape => %s\n", repoRoot)
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	// Put output binary in a directory WITH SPACES to verify shell/loader quoting.
	spaceDir := filepath.Join(t.TempDir(), "my app dir")
	if err := os.MkdirAll(spaceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(spaceDir, "hello world.com")

	res, err := gape.Build(context.Background(), ".", outPath,
		gape.WithDir(dir),
		gape.WithTargets("windows/amd64,linux/amd64,darwin/arm64"),
		gape.WithAsset("assets/msg.txt", []byte("from-zipfs")),
		gape.WithMetadata("release", "1.0.0"),
		gape.WithEnv("GOWORK=off"),
	)
	if err != nil {
		t.Fatalf("gape.Build: %v", err)
	}
	if res.Size <= 0 || res.Manifest.Metadata["release"] != "1.0.0" {
		t.Fatalf("unexpected Build result: %+v", res)
	}

	m, err := gape.Inspect(outPath)
	if err != nil {
		t.Fatalf("gape.Inspect: %v", err)
	}
	if len(m.Entries) != 3 {
		t.Fatalf("entries = %d, want 3", len(m.Entries))
	}
	if _, err := gape.Verify(outPath); err != nil {
		t.Fatalf("gape.Verify: %v", err)
	}
	rawLinux, err := gape.Extract(outPath, "linux/amd64")
	if err != nil || !bytes.HasPrefix(rawLinux, []byte("\x7fELF")) {
		t.Fatalf("gape.Extract linux/amd64 failed: err=%v prefix=%x", err, rawLinux[:min(4, len(rawLinux))])
	}
	zfs, err := gape.OpenZipFile(outPath)
	if err != nil {
		t.Fatalf("gape.OpenZipFile: %v", err)
	}
	gotAsset, err := fs.ReadFile(zfs, "assets/msg.txt")
	_ = zfs.Close()
	if err != nil || string(gotAsset) != "from-zipfs" {
		t.Fatalf("OpenZipFile asset = %q, %v", gotAsset, err)
	}

	if runtime.GOOS != "windows" {
		// 16-way concurrent virgin cold-start stress test with SPACES in GAPE_CACHE_DIR!
		cacheDir := filepath.Join(t.TempDir(), "cache with spaces")
		env := append(os.Environ(), "GAPE_CACHE_DIR="+cacheDir)

		const workers = 16
		var wg sync.WaitGroup
		errCh := make(chan error, workers)
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				cmd := exec.Command("/bin/sh", outPath, fmt.Sprintf("w%d", id))
				cmd.Env = env
				out, err := cmd.CombinedOutput()
				want := fmt.Sprintf("msg=from-zipfs args=[w%d]", id)
				if err != nil || strings.TrimSpace(string(out)) != want {
					errCh <- fmt.Errorf("worker %d: err=%v out=%q want=%q", id, err, out, want)
				}
			}(i)
		}
		wg.Wait()
		close(errCh)
		for err := range errCh {
			t.Fatal(err)
		}

		// Confirm zero payload files were written on disk on macOS/Linux (only .gape-ldr-*).
		if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
			entries, err := os.ReadDir(cacheDir)
			if err != nil {
				t.Fatalf("ReadDir(%s): %v", cacheDir, err)
			}
			if len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), ".gape-ldr-") {
				var names []string
				for _, e := range entries {
					names = append(names, e.Name())
				}
				t.Fatalf("expected only shared loader in cache dir, got %v", names)
			}
		}
	}
}

func TestRootAPIValidationErrors(t *testing.T) {
	if _, err := gape.Build(context.Background(), ".", "out.com", gape.WithJobs(0)); err == nil {
		t.Fatal("expected error for WithJobs(0)")
	}
	if _, err := gape.Build(context.Background(), ".", "out.com", gape.WithCompression("lzma")); err == nil {
		t.Fatal("expected error for unsupported compression")
	}
	if _, err := gape.Build(context.Background(), ".", "out.com",
		gape.WithOS("linux"),
		gape.WithTargetList(gape.Target{OS: "linux", Arch: "amd64"}),
	); err == nil {
		t.Fatal("expected error combining WithOS and WithTargetList")
	}
	if _, err := gape.Build(context.Background(), ".", "out.com", gape.WithAssetFile("a", "/nonexistent/path/xyz")); err == nil {
		t.Fatal("expected error for missing WithAssetFile")
	}
	if _, err := gape.Extract("nonexistent.com", "bad-target"); err == nil {
		t.Fatal("expected error for invalid Extract target")
	}
}
