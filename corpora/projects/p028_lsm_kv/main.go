package main

import (
	"fmt"
	"sort"
)

type kvEntry struct {
	key       string
	val       string
	tombstone bool
	seq       uint64
}

type ssTable struct {
	id      int
	level   int
	entries []kvEntry // sorted by key
	minKey  string
	maxKey  string
}

func newSSTable(id, level int, entries []kvEntry) *ssTable {
	cp := make([]kvEntry, len(entries))
	copy(cp, entries)
	sort.Slice(cp, func(i, j int) bool { return cp[i].key < cp[j].key })
	var minK, maxK string
	if len(cp) > 0 {
		minK = cp[0].key
		maxK = cp[len(cp)-1].key
	}
	return &ssTable{id: id, level: level, entries: cp, minKey: minK, maxKey: maxK}
}

func (s *ssTable) get(key string) (kvEntry, bool) {
	if len(s.entries) == 0 || key < s.minKey || key > s.maxKey {
		return kvEntry{}, false
	}
	idx := sort.Search(len(s.entries), func(i int) bool { return s.entries[i].key >= key })
	if idx < len(s.entries) && s.entries[idx].key == key {
		return s.entries[idx], true
	}
	return kvEntry{}, false
}

type lsmDB struct {
	memtable   map[string]kvEntry
	memLimit   int
	levels     [][]*ssTable
	maxL0      int
	nextSeq    uint64
	nextSSTID  int
	compaction int
}

func newLSMDB(memLimit, maxL0, numLevels int) *lsmDB {
	return &lsmDB{
		memtable: make(map[string]kvEntry),
		memLimit: memLimit,
		levels:   make([][]*ssTable, numLevels),
		maxL0:    maxL0,
	}
}

func (db *lsmDB) Put(key, val string) {
	db.nextSeq++
	db.memtable[key] = kvEntry{key: key, val: val, seq: db.nextSeq}
	if len(db.memtable) >= db.memLimit {
		db.Flush()
	}
}

func (db *lsmDB) Delete(key string) {
	db.nextSeq++
	db.memtable[key] = kvEntry{key: key, tombstone: true, seq: db.nextSeq}
	if len(db.memtable) >= db.memLimit {
		db.Flush()
	}
}

func (db *lsmDB) Flush() {
	if len(db.memtable) == 0 {
		return
	}
	entries := make([]kvEntry, 0, len(db.memtable))
	for _, e := range db.memtable {
		entries = append(entries, e)
	}
	db.nextSSTID++
	sst := newSSTable(db.nextSSTID, 0, entries)
	db.levels[0] = append(db.levels[0], sst)
	db.memtable = make(map[string]kvEntry)
	if len(db.levels[0]) >= db.maxL0 {
		db.compactLevel(0)
	}
}

func (db *lsmDB) compactLevel(lvl int) {
	if lvl+1 >= len(db.levels) {
		return
	}
	merged := make(map[string]kvEntry)
	isBottom := lvl+1 == len(db.levels)-1

	// Merge target level first (older), then source level (newer).
	for _, sst := range db.levels[lvl+1] {
		for _, e := range sst.entries {
			if cur, ok := merged[e.key]; !ok || e.seq > cur.seq {
				merged[e.key] = e
			}
		}
	}
	for _, sst := range db.levels[lvl] {
		for _, e := range sst.entries {
			if cur, ok := merged[e.key]; !ok || e.seq > cur.seq {
				merged[e.key] = e
			}
		}
	}

	out := make([]kvEntry, 0, len(merged))
	for _, e := range merged {
		if isBottom && e.tombstone {
			continue
		}
		out = append(out, e)
	}
	db.levels[lvl] = nil
	db.levels[lvl+1] = nil
	if len(out) > 0 {
		db.nextSSTID++
		db.levels[lvl+1] = []*ssTable{newSSTable(db.nextSSTID, lvl+1, out)}
	}
	db.compaction++
	if lvl+1 < len(db.levels)-1 && len(db.levels[lvl+1]) >= db.maxL0 {
		db.compactLevel(lvl + 1)
	}
}

func (db *lsmDB) Get(key string) (string, bool) {
	if e, ok := db.memtable[key]; ok {
		if e.tombstone {
			return "", false
		}
		return e.val, true
	}
	for lvl := 0; lvl < len(db.levels); lvl++ {
		tables := db.levels[lvl]
		for i := len(tables) - 1; i >= 0; i-- {
			if e, ok := tables[i].get(key); ok {
				if e.tombstone {
					return "", false
				}
				return e.val, true
			}
		}
	}
	return "", false
}

func (db *lsmDB) RangeScan(start, end string) []kvEntry {
	latest := make(map[string]kvEntry)
	// Scan from oldest level to newest memtable.
	for lvl := len(db.levels) - 1; lvl >= 0; lvl-- {
		for _, sst := range db.levels[lvl] {
			for _, e := range sst.entries {
				if e.key >= start && e.key <= end {
					if cur, ok := latest[e.key]; !ok || e.seq > cur.seq {
						latest[e.key] = e
					}
				}
			}
		}
	}
	for _, e := range db.memtable {
		if e.key >= start && e.key <= end {
			if cur, ok := latest[e.key]; !ok || e.seq > cur.seq {
				latest[e.key] = e
			}
		}
	}
	res := make([]kvEntry, 0, len(latest))
	for _, e := range latest {
		if !e.tombstone {
			res = append(res, e)
		}
	}
	sort.Slice(res, func(i, j int) bool { return res[i].key < res[j].key })
	return res
}

func main() {
	db := newLSMDB(8, 3, 3)
	ref := make(map[string]string)

	for i := 0; i < 60; i++ {
		k := fmt.Sprintf("k%03d", i)
		v := fmt.Sprintf("v1_%03d", i)
		db.Put(k, v)
		ref[k] = v
	}
	// Overwrite every third key and delete every fifth key.
	for i := 0; i < 60; i++ {
		k := fmt.Sprintf("k%03d", i)
		if i%3 == 0 {
			v := fmt.Sprintf("v2_%03d", i)
			db.Put(k, v)
			ref[k] = v
		}
		if i%5 == 0 {
			db.Delete(k)
			delete(ref, k)
		}
	}
	db.Flush()
	db.compactLevel(0)
	db.compactLevel(1)

	if db.compaction < 2 {
		panic("expected compactions to occur")
	}
	for i := 0; i < 60; i++ {
		k := fmt.Sprintf("k%03d", i)
		got, ok := db.Get(k)
		want, wantOK := ref[k]
		if ok != wantOK || got != want {
			panic(fmt.Sprintf("mismatch for %s: got (%q,%v) want (%q,%v)", k, got, ok, want, wantOK))
		}
	}
	// Verify bottom-level tombstones were dropped.
	for _, sst := range db.levels[len(db.levels)-1] {
		for _, e := range sst.entries {
			if e.tombstone {
				panic("tombstone survived bottom-level compaction")
			}
		}
	}
	scan := db.RangeScan("k010", "k025")
	wantCount := 0
	for i := 10; i <= 25; i++ {
		if _, ok := ref[fmt.Sprintf("k%03d", i)]; ok {
			wantCount++
		}
	}
	if len(scan) != wantCount {
		panic(fmt.Sprintf("range scan count %d != %d", len(scan), wantCount))
	}
	for i := 1; i < len(scan); i++ {
		if scan[i-1].key >= scan[i].key {
			panic("range scan not strictly sorted")
		}
	}
	fmt.Println("OK: projects/p028_lsm_kv")
}
