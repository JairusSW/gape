package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

type SuffixArray struct {
	text string
	sa   []int
	lcp  []int
}

func BuildSuffixArray(s string) *SuffixArray {
	n := len(s)
	sa := make([]int, n)
	rank := make([]int, n)
	tmp := make([]int, n)
	for i := 0; i < n; i++ {
		sa[i] = i
		rank[i] = int(s[i])
	}

	for k := 1; k < n; k <<= 1 {
		cmp := func(i, j int) bool {
			if rank[sa[i]] != rank[sa[j]] {
				return rank[sa[i]] < rank[sa[j]]
			}
			ri, rj := -1, -1
			if sa[i]+k < n {
				ri = rank[sa[i]+k]
			}
			if sa[j]+k < n {
				rj = rank[sa[j]+k]
			}
			return ri < rj
		}
		sort.Slice(sa, cmp)
		tmp[sa[0]] = 0
		for i := 1; i < n; i++ {
			tmp[sa[i]] = tmp[sa[i-1]]
			if cmp(i-1, i) {
				tmp[sa[i]]++
			}
		}
		copy(rank, tmp)
		if rank[sa[n-1]] == n-1 {
			break
		}
	}

	// Kasai's O(N) LCP construction: lcp[i] = LCP(s[sa[i]:], s[sa[i-1]:])
	lcp := make([]int, n)
	inv := make([]int, n)
	for i := 0; i < n; i++ {
		inv[sa[i]] = i
	}
	h := 0
	for i := 0; i < n; i++ {
		pos := inv[i]
		if pos == 0 {
			h = 0
			continue
		}
		j := sa[pos-1]
		for i+h < n && j+h < n && s[i+h] == s[j+h] {
			h++
		}
		lcp[pos] = h
		if h > 0 {
			h--
		}
	}

	return &SuffixArray{text: s, sa: sa, lcp: lcp}
}

// Search returns all starting indices of pattern in O(M log N + K).
func (s *SuffixArray) Search(pat string) []int {
	if len(pat) == 0 {
		return nil
	}
	n := len(s.sa)
	m := len(pat)

	lower := sort.Search(n, func(i int) bool {
		suf := s.text[s.sa[i]:]
		if len(suf) > m {
			suf = suf[:m]
		}
		return suf >= pat
	})
	upper := sort.Search(n, func(i int) bool {
		suf := s.text[s.sa[i]:]
		if len(suf) > m {
			suf = suf[:m]
		}
		return suf > pat
	})
	if lower >= upper {
		return nil
	}
	res := make([]int, upper-lower)
	copy(res, s.sa[lower:upper])
	sort.Ints(res)
	return res
}

func (s *SuffixArray) LongestRepeatedSubstring() string {
	bestLen := 0
	bestIdx := 0
	for i := 1; i < len(s.lcp); i++ {
		if s.lcp[i] > bestLen {
			bestLen = s.lcp[i]
			bestIdx = s.sa[i]
		}
	}
	return s.text[bestIdx : bestIdx+bestLen]
}

func (s *SuffixArray) DistinctSubstrings() int64 {
	n := int64(len(s.text))
	total := n * (n + 1) / 2
	for _, v := range s.lcp {
		total -= int64(v)
	}
	return total
}

func naiveSearch(text, pat string) []int {
	var res []int
	for i := 0; i+len(pat) <= len(text); i++ {
		if text[i:i+len(pat)] == pat {
			res = append(res, i)
		}
	}
	return res
}

func main() {
	// Classic banana test
	ba := BuildSuffixArray("banana")
	if lrs := ba.LongestRepeatedSubstring(); lrs != "ana" {
		panic(fmt.Sprintf("banana LRS: got %q want ana", lrs))
	}
	// Distinct substrings of "banana": 15
	if ds := ba.DistinctSubstrings(); ds != 15 {
		panic(fmt.Sprintf("banana distinct substrings: got %d want 15", ds))
	}

	// Randomized stress verification
	rng := rand.New(rand.NewSource(87))
	alphabet := "abcd"
	buf := make([]byte, 400)
	for i := range buf {
		buf[i] = alphabet[rng.Intn(len(alphabet))]
	}
	text := string(buf)
	sa := BuildSuffixArray(text)

	// Verify suffix ordering and LCP values directly
	for i := 1; i < len(sa.sa); i++ {
		a := text[sa.sa[i-1]:]
		b := text[sa.sa[i]:]
		if a >= b {
			panic("suffix array not strictly sorted")
		}
		l := 0
		for l < len(a) && l < len(b) && a[l] == b[l] {
			l++
		}
		if sa.lcp[i] != l {
			panic(fmt.Sprintf("LCP mismatch at %d: got %d want %d", i, sa.lcp[i], l))
		}
	}

	// Verify substring search on 100 queries (present and absent)
	for q := 0; q < 100; q++ {
		var pat string
		if q%2 == 0 {
			pos := rng.Intn(len(text))
			ml := len(text) - pos
			if ml > 8 {
				ml = 8
			}
			pat = text[pos : pos+rng.Intn(ml)+1]
		} else {
			pb := make([]byte, rng.Intn(5)+1)
			for i := range pb {
				pb[i] = alphabet[rng.Intn(len(alphabet))]
			}
			pat = string(pb)
		}
		got := sa.Search(pat)
		want := naiveSearch(text, pat)
		if len(got) != len(want) {
			panic("search count mismatch")
		}
		for i := range got {
			if got[i] != want[i] {
				panic("search index mismatch")
			}
		}
	}

	// Verify LRS actually appears >= 2 times and no longer substring repeats on smaller string
	small := text[:60]
	smallSA := BuildSuffixArray(small)
	lrs := smallSA.LongestRepeatedSubstring()
	if strings.Count(small, lrs) < 2 && len(smallSA.Search(lrs)) < 2 {
		panic("LRS does not repeat")
	}
	seen := make(map[string]int)
	bestNaive := 0
	for i := 0; i < len(small); i++ {
		for j := i + 1; j <= len(small); j++ {
			sub := small[i:j]
			seen[sub]++
			if seen[sub] >= 2 && len(sub) > bestNaive {
				bestNaive = len(sub)
			}
		}
	}
	if len(lrs) != bestNaive {
		panic(fmt.Sprintf("LRS len mismatch: got %d want %d", len(lrs), bestNaive))
	}
	if smallSA.DistinctSubstrings() != int64(len(seen)) {
		panic("distinct substrings count mismatch")
	}

	fmt.Println("OK: projects/p087_suffix_array")
}
