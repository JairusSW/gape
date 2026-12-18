package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"sort"
	"strings"
)

type gitStore struct {
	objects map[string][]byte // sha1 hex -> zlib-compressed git object
}

func newGitStore() *gitStore {
	return &gitStore{objects: make(map[string][]byte)}
}

func (gs *gitStore) WriteObject(objType string, content []byte) string {
	header := fmt.Sprintf("%s %d\x00", objType, len(content))
	raw := make([]byte, len(header)+len(content))
	copy(raw, header)
	copy(raw[len(header):], content)

	sum := sha1.Sum(raw)
	oid := hex.EncodeToString(sum[:])

	if _, exists := gs.objects[oid]; !exists {
		var buf bytes.Buffer
		zw := zlib.NewWriter(&buf)
		if _, err := zw.Write(raw); err != nil {
			panic(err)
		}
		if err := zw.Close(); err != nil {
			panic(err)
		}
		gs.objects[oid] = buf.Bytes()
	}
	return oid
}

func (gs *gitStore) ReadObject(oid string) (string, []byte, bool) {
	comp, ok := gs.objects[oid]
	if !ok {
		return "", nil, false
	}
	zr, err := zlib.NewReader(bytes.NewReader(comp))
	if err != nil {
		panic(err)
	}
	raw, err := io.ReadAll(zr)
	zr.Close()
	if err != nil {
		panic(err)
	}
	nul := bytes.IndexByte(raw, 0)
	if nul < 0 {
		panic("corrupt git object")
	}
	parts := strings.SplitN(string(raw[:nul]), " ", 2)
	return parts[0], raw[nul+1:], true
}

type treeEntry struct {
	mode string
	name string
	oid  string
}

func (gs *gitStore) WriteTree(entries []treeEntry) string {
	cp := append([]treeEntry(nil), entries...)
	sort.Slice(cp, func(i, j int) bool { return cp[i].name < cp[j].name })
	var buf bytes.Buffer
	for _, e := range cp {
		fmt.Fprintf(&buf, "%s %s\x00", e.mode, e.name)
		rawHash, err := hex.DecodeString(e.oid)
		if err != nil || len(rawHash) != 20 {
			panic("invalid oid")
		}
		buf.Write(rawHash)
	}
	return gs.WriteObject("tree", buf.Bytes())
}

func (gs *gitStore) ReadTree(oid string) []treeEntry {
	typ, data, ok := gs.ReadObject(oid)
	if !ok || typ != "tree" {
		panic("not a tree")
	}
	var out []treeEntry
	pos := 0
	for pos < len(data) {
		nul := bytes.IndexByte(data[pos:], 0)
		if nul < 0 {
			panic("corrupt tree")
		}
		header := string(data[pos : pos+nul])
		parts := strings.SplitN(header, " ", 2)
		hashStart := pos + nul + 1
		hashEnd := hashStart + 20
		out = append(out, treeEntry{
			mode: parts[0],
			name: parts[1],
			oid:  hex.EncodeToString(data[hashStart:hashEnd]),
		})
		pos = hashEnd
	}
	return out
}

func (gs *gitStore) WriteCommit(treeOID, parentOID, author, msg string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "tree %s\n", treeOID)
	if parentOID != "" {
		fmt.Fprintf(&sb, "parent %s\n", parentOID)
	}
	fmt.Fprintf(&sb, "author %s\n\n%s\n", author, msg)
	return gs.WriteObject("commit", []byte(sb.String()))
}

func main() {
	gs := newGitStore()

	// Write blobs and verify content-addressable deduplication.
	b1 := gs.WriteObject("blob", []byte("hello world\n"))
	b1Dup := gs.WriteObject("blob", []byte("hello world\n"))
	if b1 != b1Dup {
		panic("identical blobs produced different SHA-1")
	}
	// Verify exact Git SHA-1 for "hello world\n" blob ("blob 12\x00hello world\n").
	if b1 != "3b18e512dba79e4c8300dd08aeb37f8e728b8dad" {
		panic(fmt.Sprintf("git blob SHA-1 mismatch: got %s", b1))
	}
	b2 := gs.WriteObject("blob", []byte("package main\n"))

	tree1 := gs.WriteTree([]treeEntry{
		{mode: "100644", name: "README.md", oid: b1},
		{mode: "100644", name: "main.go", oid: b2},
	})
	commit1 := gs.WriteCommit(tree1, "", "Alice <a@example.com>", "initial commit")

	// Second commit modifies README.md, reuses main.go blob.
	b1v2 := gs.WriteObject("blob", []byte("hello git store\n"))
	tree2 := gs.WriteTree([]treeEntry{
		{mode: "100644", name: "README.md", oid: b1v2},
		{mode: "100644", name: "main.go", oid: b2},
	})
	commit2 := gs.WriteCommit(tree2, commit1, "Alice <a@example.com>", "update readme")

	// Verify 7 unique objects (3 blobs + 2 trees + 2 commits).
	if len(gs.objects) != 7 {
		panic(fmt.Sprintf("expected 7 objects, got %d", len(gs.objects)))
	}

	// Walk commit2 -> tree2 -> blobs and verify contents.
	typ, cData, ok := gs.ReadObject(commit2)
	if !ok || typ != "commit" || !strings.Contains(string(cData), "parent "+commit1) {
		panic("commit2 verification failed")
	}
	entries := gs.ReadTree(tree2)
	if len(entries) != 2 || entries[0].name != "README.md" || entries[1].name != "main.go" {
		panic(fmt.Sprintf("tree2 entries mismatch: %+v", entries))
	}
	_, readmeBytes, _ := gs.ReadObject(entries[0].oid)
	if string(readmeBytes) != "hello git store\n" {
		panic("readme blob content mismatch")
	}

	fmt.Println("OK: projects/p050_git_object_store")
}
