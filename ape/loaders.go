// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 Jairus Tanaka <me@jairus.dev>

package ape

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

// LoaderVersion identifies the on-disk cache filename (.gape-ldr-<version>)
// shared across all gape executables on a host.
const LoaderVersion = "5"

// Embedded native fast-loaders (gzip-compressed to minimize APE overhead;
// decompressed once per host into ~/.cache/gape/.gape-ldr-<ver>).

//go:embed loaders/darwin_universal.bin.gz
var darwinUniversalLoaderGZ []byte

//go:embed loaders/linux_amd64.bin.gz
var linuxAMD64LoaderGZ []byte

//go:embed loaders/linux_arm64.bin.gz
var linuxARM64LoaderGZ []byte

//go:embed loaders/freebsd_amd64.bin.gz
var freebsdAMD64LoaderGZ []byte

//go:embed loaders/freebsd_arm64.bin.gz
var freebsdARM64LoaderGZ []byte

//go:embed loaders/windows_amd64.bin.gz
var windowsAMD64LoaderGZ []byte

var (
	winLoaderOnce sync.Once
	winLoaderPE   []byte
	winLoaderErr  error
)

// windowsAMD64LoaderPE returns the decompressed freestanding Windows PE64
// self-extracting in-memory loader embedded at offset 0 of Zstd-compressed APEs.
func windowsAMD64LoaderPE() ([]byte, error) {
	winLoaderOnce.Do(func() {
		gr, err := gzip.NewReader(bytes.NewReader(windowsAMD64LoaderGZ))
		if err != nil {
			winLoaderErr = err
			return
		}
		defer gr.Close()
		winLoaderPE, winLoaderErr = io.ReadAll(gr)
	})
	return winLoaderPE, winLoaderErr
}

type embeddedLoaderSpec struct {
	zipPath string
	dataGZ  []byte
}

func loaderForTarget(osName, arch string) (embeddedLoaderSpec, bool) {
	switch osName {
	case "darwin":
		if arch == "arm64" || arch == "amd64" {
			return embeddedLoaderSpec{zipPath: ".gape/ldr-darwin.gz", dataGZ: darwinUniversalLoaderGZ}, true
		}
	case "linux":
		switch arch {
		case "amd64":
			return embeddedLoaderSpec{zipPath: ".gape/ldr-linux-amd64.gz", dataGZ: linuxAMD64LoaderGZ}, true
		case "arm64":
			return embeddedLoaderSpec{zipPath: ".gape/ldr-linux-arm64.gz", dataGZ: linuxARM64LoaderGZ}, true
		}
	case "freebsd":
		switch arch {
		case "amd64":
			return embeddedLoaderSpec{zipPath: ".gape/ldr-freebsd-amd64.gz", dataGZ: freebsdAMD64LoaderGZ}, true
		case "arm64":
			return embeddedLoaderSpec{zipPath: ".gape/ldr-freebsd-arm64.gz", dataGZ: freebsdARM64LoaderGZ}, true
		}
	}
	return embeddedLoaderSpec{}, false
}

func hasNativeLoader(osName, arch string) bool {
	_, ok := loaderForTarget(osName, arch)
	return ok
}

// HostLoaderBinary returns the decompressed native gape fast-loader executable
// for the current host OS and architecture.
func HostLoaderBinary() ([]byte, error) {
	spec, ok := loaderForTarget(runtime.GOOS, runtime.GOARCH)
	if !ok {
		return nil, fmt.Errorf("ape: no native fast-loader available for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	gr, err := gzip.NewReader(bytes.NewReader(spec.dataGZ))
	if err != nil {
		return nil, fmt.Errorf("ape: open embedded loader gzip: %w", err)
	}
	defer gr.Close()
	return io.ReadAll(gr)
}

// InstallHostLoader writes the native gape fast-loader for the current host
// into cacheDir (or the default gape cache directory if cacheDir is empty),
// enabling zero-fork, zero-disk-write cold starts for all gape binaries.
func InstallHostLoader(cacheDir string) (string, error) {
	raw, err := HostLoaderBinary()
	if err != nil {
		return "", err
	}
	if cacheDir == "" {
		if env := os.Getenv("GAPE_CACHE_DIR"); env != "" {
			cacheDir = env
		} else if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
			cacheDir = filepath.Join(xdg, "gape")
		} else if home, err := os.UserHomeDir(); err == nil && home != "" {
			cacheDir = filepath.Join(home, ".cache", "gape")
		} else {
			cacheDir = filepath.Join(os.TempDir(), fmt.Sprintf(".gape-%d", os.Getuid()))
		}
	}
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		return "", err
	}
	dst := filepath.Join(cacheDir, ".gape-ldr-"+LoaderVersion)
	return writeExecutableAtomically(dst, raw)
}

func writeExecutableAtomically(dst string, raw []byte) (string, error) {
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, ".gape-ldr-tmp-*")
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Chmod(0o755); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return "", err
	}
	cleanup = false
	return dst, nil
}
