package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"
)

type vnodeKind int

const (
	kindFile vnodeKind = iota
	kindDir
	kindSymlink
)

type memNode struct {
	name     string
	kind     vnodeKind
	mode     fs.FileMode
	modTime  time.Time
	data     []byte
	target   string
	children map[string]*memNode
}

type memFileInfo struct {
	node *memNode
}

func (fi memFileInfo) Name() string       { return fi.node.name }
func (fi memFileInfo) Size() int64        { return int64(len(fi.node.data)) }
func (fi memFileInfo) Mode() fs.FileMode  { return fi.node.mode }
func (fi memFileInfo) ModTime() time.Time { return fi.node.modTime }
func (fi memFileInfo) IsDir() bool        { return fi.node.kind == kindDir }
func (fi memFileInfo) Sys() any           { return nil }

type memDirEntry struct {
	node *memNode
}

func (de memDirEntry) Name() string               { return de.node.name }
func (de memDirEntry) IsDir() bool                { return de.node.kind == kindDir }
func (de memDirEntry) Type() fs.FileMode          { return de.node.mode.Type() }
func (de memDirEntry) Info() (fs.FileInfo, error) { return memFileInfo{de.node}, nil }

type memFile struct {
	node   *memNode
	reader *bytes.Reader
	entries []fs.DirEntry
	dirOff int
}

func (f *memFile) Stat() (fs.FileInfo, error) { return memFileInfo{f.node}, nil }
func (f *memFile) Read(p []byte) (int, error) {
	if f.node.kind == kindDir {
		return 0, &fs.PathError{Op: "read", Path: f.node.name, Err: fs.ErrInvalid}
	}
	return f.reader.Read(p)
}
func (f *memFile) Close() error { return nil }

func (f *memFile) ReadDir(n int) ([]fs.DirEntry, error) {
	if f.node.kind != kindDir {
		return nil, &fs.PathError{Op: "readdir", Path: f.node.name, Err: fs.ErrInvalid}
	}
	if n <= 0 {
		out := f.entries[f.dirOff:]
		f.dirOff = len(f.entries)
		return out, nil
	}
	if f.dirOff >= len(f.entries) {
		return nil, io.EOF
	}
	end := f.dirOff + n
	if end > len(f.entries) {
		end = len(f.entries)
	}
	out := f.entries[f.dirOff:end]
	f.dirOff = end
	return out, nil
}

type memFS struct {
	root *memNode
	now  time.Time
}

func newMemFS() *memFS {
	t := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return &memFS{
		root: &memNode{
			name:     ".",
			kind:     kindDir,
			mode:     fs.ModeDir | 0755,
			modTime:  t,
			children: make(map[string]*memNode),
		},
		now: t,
	}
}

func (m *memFS) MkdirAll(p string, perm fs.FileMode) error {
	if !fs.ValidPath(p) {
		return fs.ErrInvalid
	}
	if p == "." {
		return nil
	}
	cur := m.root
	for _, seg := range strings.Split(p, "/") {
		nxt, ok := cur.children[seg]
		if !ok {
			nxt = &memNode{
				name:     seg,
				kind:     kindDir,
				mode:     fs.ModeDir | (perm & fs.ModePerm),
				modTime:  m.now,
				children: make(map[string]*memNode),
			}
			cur.children[seg] = nxt
		} else if nxt.kind != kindDir {
			return fs.ErrExist
		}
		cur = nxt
	}
	return nil
}

func (m *memFS) WriteFile(p string, data []byte, perm fs.FileMode) error {
	if !fs.ValidPath(p) || p == "." {
		return fs.ErrInvalid
	}
	dir, base := path.Dir(p), path.Base(p)
	if err := m.MkdirAll(dir, 0755); err != nil {
		return err
	}
	parent, err := m.resolve(dir, 0)
	if err != nil {
		return err
	}
	parent.children[base] = &memNode{
		name:    base,
		kind:    kindFile,
		mode:    perm & fs.ModePerm,
		modTime: m.now,
		data:    append([]byte(nil), data...),
	}
	return nil
}

func (m *memFS) Symlink(target, linkPath string) error {
	if !fs.ValidPath(linkPath) || linkPath == "." {
		return fs.ErrInvalid
	}
	dir, base := path.Dir(linkPath), path.Base(linkPath)
	if err := m.MkdirAll(dir, 0755); err != nil {
		return err
	}
	parent, err := m.resolve(dir, 0)
	if err != nil {
		return err
	}
	parent.children[base] = &memNode{
		name:    base,
		kind:    kindSymlink,
		mode:    fs.ModeSymlink | 0777,
		modTime: m.now,
		target:  target,
	}
	return nil
}

func (m *memFS) resolve(p string, depth int) (*memNode, error) {
	if depth > 8 {
		return nil, fs.ErrInvalid
	}
	if p == "." {
		return m.root, nil
	}
	segs := strings.Split(p, "/")
	cur := m.root
	for i, seg := range segs {
		if cur.kind != kindDir {
			return nil, fs.ErrNotExist
		}
		nxt, ok := cur.children[seg]
		if !ok {
			return nil, fs.ErrNotExist
		}
		if nxt.kind == kindSymlink {
			prefix := strings.Join(segs[:i], "/")
			resolved := path.Clean(path.Join(prefix, nxt.target))
			if i+1 < len(segs) {
				resolved = path.Join(resolved, strings.Join(segs[i+1:], "/"))
			}
			resolved = strings.TrimPrefix(resolved, "/")
			return m.resolve(resolved, depth+1)
		}
		cur = nxt
	}
	return cur, nil
}

func (m *memFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	node, err := m.resolve(name, 0)
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	if node.kind == kindFile && node.mode.Perm()&0444 == 0 {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
	}
	f := &memFile{node: node}
	if node.kind == kindFile {
		f.reader = bytes.NewReader(node.data)
	} else if node.kind == kindDir {
		names := make([]string, 0, len(node.children))
		for k := range node.children {
			names = append(names, k)
		}
		sort.Strings(names)
		f.entries = make([]fs.DirEntry, len(names))
		for i, k := range names {
			f.entries[i] = memDirEntry{node: node.children[k]}
		}
	}
	return f, nil
}

var _ fs.FS = (*memFS)(nil)

func main() {
	vfs := newMemFS()
	if err := vfs.WriteFile("etc/app.conf", []byte("port=8080\n"), 0644); err != nil {
		panic(err)
	}
	if err := vfs.WriteFile("etc/secret.key", []byte("topsecret"), 0000); err != nil {
		panic(err)
	}
	if err := vfs.Symlink("app.conf", "etc/current.conf"); err != nil {
		panic(err)
	}

	// Read through symlink using standard io/fs.ReadFile.
	b, err := fs.ReadFile(vfs, "etc/current.conf")
	if err != nil || string(b) != "port=8080\n" {
		panic(fmt.Sprintf("symlink read failed: %q err=%v", string(b), err))
	}

	// Permission denied check on 0000 file.
	if _, err := fs.ReadFile(vfs, "etc/secret.key"); err == nil {
		panic("expected permission error on 0000 file")
	}

	// WalkDir over the VFS.
	var walked []string
	err = fs.WalkDir(vfs, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		walked = append(walked, p)
		return nil
	})
	if err != nil {
		panic(err)
	}
	if len(walked) != 5 { // ".", "etc", "etc/app.conf", "etc/current.conf", "etc/secret.key"
		panic(fmt.Sprintf("unexpected walk results: %v", walked))
	}

	fmt.Println("OK: projects/p051_vfs_memfs")
}
