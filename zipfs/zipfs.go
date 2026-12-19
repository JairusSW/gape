// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0
// Copyright (c) 2026 Jairus Tanaka <me@jairus.dev>

// Package zipfs exposes the PKZIP overlay embedded inside a running go-ape APE
// executable as a standard io/fs.FS (matching Cosmopolitan's /zip virtual
// filesystem).
package zipfs

import (
	"archive/zip"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// Captured at package init before user code can call os.Chdir.
var (
	initExePath    string
	initArg0Path   string
	initSourcePath string
)

func init() {
	if exe, err := os.Executable(); err == nil && exe != "" {
		initExePath = exe
	}
	if len(os.Args) > 0 && os.Args[0] != "" {
		a0 := os.Args[0]
		if filepath.IsAbs(a0) {
			initArg0Path = a0
		} else if cwd, err := os.Getwd(); err == nil {
			joined := filepath.Join(cwd, a0)
			if _, statErr := os.Stat(joined); statErr == nil {
				initArg0Path = joined
			}
		}
		if initArg0Path == "" {
			if p, err := exec.LookPath(a0); err == nil && p != "" {
				if abs, err := filepath.Abs(p); err == nil {
					initArg0Path = abs
				} else {
					initArg0Path = p
				}
			}
		}
	}
	// A plain POSIX shell cannot set argv[0]. The bootstrap supplies the path
	// of the APE and the extracted executable it launched.
	if cached := os.Getenv("GOAPE_PAYLOAD"); cached != "" {
		if sameExecutablePath(cached, initExePath) || sameExecutablePath(cached, initArg0Path) {
			if source := os.Getenv("GOAPE_SOURCE"); source != "" {
				initSourcePath, _ = filepath.Abs(source)
			}
		}
	}
}

func sameExecutablePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA == nil && errB == nil && absA == absB {
		return true
	}
	fiA, errA := os.Stat(a)
	fiB, errB := os.Stat(b)
	if errA == nil && errB == nil && os.SameFile(fiA, fiB) {
		return true
	}
	realA, errA := filepath.EvalSymlinks(a)
	realB, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && realA == realB
}

// FS wraps a zip.ReadCloser opened on an executable's PKZIP overlay.
type FS struct {
	rc        *zip.ReadCloser
	closeOnce sync.Once
	closeErr  error
}

// Open locates the running APE executable and mounts its embedded PKZIP archive
// as a read-only fs.FS. Safe to call even after os.Chdir. Call Close when finished.
func Open() (*FS, error) {
	var lastErr error
	for _, p := range candidateSelfPaths() {
		if p == "" {
			continue
		}
		rc, err := zip.OpenReader(p)
		if err == nil {
			return &FS{rc: rc}, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = errors.New("zipfs: unable to locate running APE executable")
	}
	return nil, lastErr
}

// OpenPath mounts any APE (or ZIP) file path as a read-only fs.FS.
func OpenPath(path string) (*FS, error) {
	rc, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	return &FS{rc: rc}, nil
}

// Compile-time checks that *FS implements standard io/fs extension interfaces.
var (
	_ fs.FS         = (*FS)(nil)
	_ fs.ReadFileFS = (*FS)(nil)
	_ fs.ReadDirFS  = (*FS)(nil)
	_ fs.StatFS     = (*FS)(nil)
)

// Open implements fs.FS.
func (z *FS) Open(name string) (fs.File, error) {
	if z == nil || z.rc == nil {
		return nil, fs.ErrClosed
	}
	return z.rc.Open(name)
}

// ReadFile implements fs.ReadFileFS, reading the named file from the PKZIP archive.
func (z *FS) ReadFile(name string) ([]byte, error) {
	if z == nil || z.rc == nil {
		return nil, fs.ErrClosed
	}
	return fs.ReadFile(z.rc, name)
}

// ReadDir implements fs.ReadDirFS, listing entries in the named directory.
func (z *FS) ReadDir(name string) ([]fs.DirEntry, error) {
	if z == nil || z.rc == nil {
		return nil, fs.ErrClosed
	}
	return fs.ReadDir(z.rc, name)
}

// Stat implements fs.StatFS, returning FileInfo for the named file or directory.
func (z *FS) Stat(name string) (fs.FileInfo, error) {
	if z == nil || z.rc == nil {
		return nil, fs.ErrClosed
	}
	return fs.Stat(z.rc, name)
}

// Close releases the underlying file handle. Safe to call multiple times.
func (z *FS) Close() error {
	if z == nil || z.rc == nil {
		return nil
	}
	z.closeOnce.Do(func() {
		z.closeErr = z.rc.Close()
	})
	return z.closeErr
}

func candidateSelfPaths() []string {
	seen := make(map[string]bool, 4)
	var out []string
	add := func(p string) {
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	add(initSourcePath)
	add(initExePath)
	add(initArg0Path)
	if exe, err := os.Executable(); err == nil {
		add(exe)
	}
	if len(os.Args) > 0 && os.Args[0] != "" {
		add(os.Args[0])
		if p, err := exec.LookPath(os.Args[0]); err == nil {
			add(p)
		}
	}
	return out
}
