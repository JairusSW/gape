package main

import (
	"fmt"
	"math/rand"
	"sort"
)

type acNode struct {
	next     map[byte]int
	fail     int
	dictLink int
	outputs  []int // pattern IDs ending at this node
}

type AhoCorasick struct {
	nodes    []acNode
	patterns []string
}

type Match struct {
	PatternID int
	Start     int
	End       int
}

func NewAhoCorasick(patterns []string) *AhoCorasick {
	ac := &AhoCorasick{
		nodes:    []acNode{{next: make(map[byte]int), dictLink: -1}},
		patterns: append([]string(nil), patterns...),
	}
	for id, pat := range patterns {
		if len(pat) == 0 {
			continue
		}
		curr := 0
		for i := 0; i < len(pat); i++ {
			ch := pat[i]
			nxt, ok := ac.nodes[curr].next[ch]
			if !ok {
				nxt = len(ac.nodes)
				ac.nodes = append(ac.nodes, acNode{next: make(map[byte]int), dictLink: -1})
				ac.nodes[curr].next[ch] = nxt
			}
			curr = nxt
		}
		ac.nodes[curr].outputs = append(ac.nodes[curr].outputs, id)
	}

	// Build failure links and dictionary suffix links via BFS
	queue := make([]int, 0, len(ac.nodes))
	for _, child := range ac.nodes[0].next {
		ac.nodes[child].fail = 0
		ac.nodes[child].dictLink = -1
		queue = append(queue, child)
	}

	for head := 0; head < len(queue); head++ {
		u := queue[head]
		for ch, v := range ac.nodes[u].next {
			f := ac.nodes[u].fail
			for f != 0 {
				if _, ok := ac.nodes[f].next[ch]; ok {
					break
				}
				f = ac.nodes[f].fail
			}
			if nxt, ok := ac.nodes[f].next[ch]; ok {
				ac.nodes[v].fail = nxt
			} else {
				ac.nodes[v].fail = 0
			}
			fv := ac.nodes[v].fail
			if len(ac.nodes[fv].outputs) > 0 {
				ac.nodes[v].dictLink = fv
			} else {
				ac.nodes[v].dictLink = ac.nodes[fv].dictLink
			}
			queue = append(queue, v)
		}
	}

	return ac
}

func (ac *AhoCorasick) Search(text string) []Match {
	var matches []Match
	state := 0
	for i := 0; i < len(text); i++ {
		ch := text[i]
		for state != 0 {
			if _, ok := ac.nodes[state].next[ch]; ok {
				break
			}
			state = ac.nodes[state].fail
		}
		if nxt, ok := ac.nodes[state].next[ch]; ok {
			state = nxt
		} else {
			state = 0
		}

		// Collect direct outputs and dictionary suffix link outputs
		for cur := state; cur != -1; cur = ac.nodes[cur].dictLink {
			for _, id := range ac.nodes[cur].outputs {
				plen := len(ac.patterns[id])
				matches = append(matches, Match{
					PatternID: id,
					Start:     i - plen + 1,
					End:       i + 1,
				})
			}
			if cur == 0 {
				break
			}
		}
	}
	return matches
}

func naiveMultiSearch(text string, patterns []string) []Match {
	var matches []Match
	for id, pat := range patterns {
		if len(pat) == 0 {
			continue
		}
		for i := 0; i+len(pat) <= len(text); i++ {
			if text[i:i+len(pat)] == pat {
				matches = append(matches, Match{PatternID: id, Start: i, End: i + len(pat)})
			}
		}
	}
	return matches
}

func sortMatches(ms []Match) {
	sort.Slice(ms, func(i, j int) bool {
		if ms[i].Start != ms[j].Start {
			return ms[i].Start < ms[j].Start
		}
		if ms[i].End != ms[j].End {
			return ms[i].End < ms[j].End
		}
		return ms[i].PatternID < ms[j].PatternID
	})
}

func assertMatchesEqual(got, want []Match) {
	sortMatches(got)
	sortMatches(want)
	if len(got) != len(want) {
		panic(fmt.Sprintf("match count mismatch: got %d want %d", len(got), len(want)))
	}
	for i := range got {
		if got[i] != want[i] {
			panic(fmt.Sprintf("match %d mismatch: got %+v want %+v", i, got[i], want[i]))
		}
	}
}

func main() {
	// Classic overlapping & nested pattern test
	pats1 := []string{"he", "she", "his", "hers", "a", "ab", "bab", "bc", "bca", "c", "caa", "she"}
	text1 := "ushers and his abccababcabcaa"
	ac1 := NewAhoCorasick(pats1)
	assertMatchesEqual(ac1.Search(text1), naiveMultiSearch(text1, pats1))

	// Randomized stress test with dense overlaps
	rng := rand.New(rand.NewSource(88))
	alphabet := "abc"
	pats2 := make([]string, 40)
	for i := range pats2 {
		l := rng.Intn(5) + 1
		b := make([]byte, l)
		for j := range b {
			b[j] = alphabet[rng.Intn(len(alphabet))]
		}
		pats2[i] = string(b)
	}
	tb := make([]byte, 600)
	for i := range tb {
		tb[i] = alphabet[rng.Intn(len(alphabet))]
	}
	text2 := string(tb)
	ac2 := NewAhoCorasick(pats2)
	got := ac2.Search(text2)
	want := naiveMultiSearch(text2, pats2)
	assertMatchesEqual(got, want)
	if len(got) == 0 {
		panic("expected non-empty matches in stress test")
	}

	fmt.Println("OK: projects/p088_aho_corasick")
}
