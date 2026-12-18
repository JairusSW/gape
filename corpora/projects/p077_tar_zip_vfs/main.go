package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"fmt"
	"hash/crc32"
	"io"
	"sort"
	"time"
)

type VFSFile struct {
	Name    string
	Mode    int64
	ModTime time.Time
	Data    []byte
}

type VFS map[string]VFSFile

func PackTarGz(v VFS) ([]byte, error) {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)

	names := sortedKeys(v)
	for _, name := range names {
		f := v[name]
		hdr := &tar.Header{
			Name:    f.Name,
			Mode:    f.Mode,
			Size:    int64(len(f.Data)),
			ModTime: f.ModTime.UTC().Truncate(time.Second),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return nil, err
		}
		if _, err := tw.Write(f.Data); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func UnpackTarGz(raw []byte) (VFS, error) {
	gr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	out := make(VFS)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		out[hdr.Name] = VFSFile{
			Name:    hdr.Name,
			Mode:    hdr.Mode,
			ModTime: hdr.ModTime.UTC().Truncate(time.Second),
			Data:    data,
		}
	}
	return out, nil
}

func PackZip(v VFS) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range sortedKeys(v) {
		f := v[name]
		fh := &zip.FileHeader{
			Name:     f.Name,
			Method:   zip.Deflate,
			Modified: f.ModTime.UTC().Truncate(2 * time.Second),
		}
		w, err := zw.CreateHeader(fh)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(f.Data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func UnpackZip(raw []byte) (VFS, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, err
	}
	out := make(VFS)
	for _, zf := range zr.File {
		rc, err := zf.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			return nil, err
		}
		if crc32.ChecksumIEEE(data) != zf.CRC32 {
			return nil, fmt.Errorf("CRC32 mismatch on %s", zf.Name)
		}
		out[zf.Name] = VFSFile{
			Name:    zf.Name,
			Mode:    0644,
			ModTime: zf.Modified.UTC(),
			Data:    data,
		}
	}
	return out, nil
}

type DiffResult struct {
	Added    []string
	Removed  []string
	Modified []string
}

func DiffVFS(a, b VFS) DiffResult {
	var res DiffResult
	for k, fa := range a {
		fb, ok := b[k]
		if !ok {
			res.Removed = append(res.Removed, k)
		} else if !bytes.Equal(fa.Data, fb.Data) {
			res.Modified = append(res.Modified, k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			res.Added = append(res.Added, k)
		}
	}
	sort.Strings(res.Added)
	sort.Strings(res.Removed)
	sort.Strings(res.Modified)
	return res
}

func sortedKeys(v VFS) []string {
	keys := make([]string, 0, len(v))
	for k := range v {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	ts := time.Date(2025, 6, 15, 12, 30, 0, 0, time.UTC)
	orig := VFS{
		"README.md":       {Name: "README.md", Mode: 0644, ModTime: ts, Data: []byte("# Project\nHello world!\n")},
		"bin/app.sh":      {Name: "bin/app.sh", Mode: 0755, ModTime: ts, Data: []byte("#!/bin/sh\necho hi\n")},
		"data/matrix.bin": {Name: "data/matrix.bin", Mode: 0600, ModTime: ts, Data: bytes.Repeat([]byte{0x12, 0x34, 0x56, 0x78}, 256)},
	}

	tgzBytes, err := PackTarGz(orig)
	assert(err == nil && len(tgzBytes) > 0, "pack tar.gz")
	fromTgz, err := UnpackTarGz(tgzBytes)
	assert(err == nil && len(fromTgz) == 3, "unpack tar.gz")
	assert(fromTgz["bin/app.sh"].Mode == 0755, "tar mode preserved")

	zipBytes, err := PackZip(orig)
	assert(err == nil && len(zipBytes) > 0, "pack zip")
	fromZip, err := UnpackZip(zipBytes)
	assert(err == nil && len(fromZip) == 3, "unpack zip with CRC32 verify")

	// Cross-format diff must be empty
	d0 := DiffVFS(fromTgz, fromZip)
	assert(len(d0.Added) == 0 && len(d0.Removed) == 0 && len(d0.Modified) == 0, "tar.gz and zip identical")

	// Mutate copy and verify diff
	modified := VFS{
		"README.md":       {Name: "README.md", Mode: 0644, ModTime: ts, Data: []byte("# Project v2\n")},
		"data/matrix.bin": orig["data/matrix.bin"],
		"new/config.json": {Name: "new/config.json", Mode: 0644, ModTime: ts, Data: []byte(`{"ok":true}`)},
	}
	diff := DiffVFS(fromZip, modified)
	assert(len(diff.Added) == 1 && diff.Added[0] == "new/config.json", "diff added")
	assert(len(diff.Removed) == 1 && diff.Removed[0] == "bin/app.sh", "diff removed")
	assert(len(diff.Modified) == 1 && diff.Modified[0] == "README.md", "diff modified")

	fmt.Println("OK: projects/p077_tar_zip_vfs")
}
