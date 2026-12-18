package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

// --- String Compact Radix Trie ---

type radixNode struct {
	prefix   string
	hasVal   bool
	val      int
	children []*radixNode
}

type RadixTrie struct {
	root *radixNode
}

func NewRadixTrie() *RadixTrie {
	return &RadixTrie{root: &radixNode{}}
}

func lcpLen(a, b string) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return i
}

func (rt *RadixTrie) Insert(key string, val int) {
	curr := rt.root
	rem := key
	for {
		if len(rem) == 0 {
			curr.hasVal = true
			curr.val = val
			return
		}
		var matched *radixNode
		matchIdx := -1
		for i, ch := range curr.children {
			if ch.prefix[0] == rem[0] {
				matched = ch
				matchIdx = i
				break
			}
		}
		if matched == nil {
			curr.children = append(curr.children, &radixNode{
				prefix: rem,
				hasVal: true,
				val:    val,
			})
			return
		}
		common := lcpLen(matched.prefix, rem)
		if common == len(matched.prefix) {
			curr = matched
			rem = rem[common:]
			continue
		}
		// Split matched edge at common prefix
		split := &radixNode{
			prefix: matched.prefix[:common],
		}
		matched.prefix = matched.prefix[common:]
		split.children = append(split.children, matched)
		curr.children[matchIdx] = split

		rem = rem[common:]
		if len(rem) == 0 {
			split.hasVal = true
			split.val = val
		} else {
			split.children = append(split.children, &radixNode{
				prefix: rem,
				hasVal: true,
				val:    val,
			})
		}
		return
	}
}

func (rt *RadixTrie) Get(key string) (int, bool) {
	curr := rt.root
	rem := key
	for len(rem) > 0 {
		var next *radixNode
		for _, ch := range curr.children {
			if strings.HasPrefix(rem, ch.prefix) {
				next = ch
				break
			}
		}
		if next == nil {
			return 0, false
		}
		rem = rem[len(next.prefix):]
		curr = next
	}
	return curr.val, curr.hasVal
}

func (rt *RadixTrie) LongestPrefixMatch(key string) (string, int, bool) {
	curr := rt.root
	rem := key
	matchedLen := 0
	bestLen := -1
	var bestVal int
	if curr.hasVal {
		bestLen = 0
		bestVal = curr.val
	}
	for len(rem) > 0 {
		var next *radixNode
		for _, ch := range curr.children {
			if strings.HasPrefix(rem, ch.prefix) {
				next = ch
				break
			}
		}
		if next == nil {
			break
		}
		matchedLen += len(next.prefix)
		rem = rem[len(next.prefix):]
		curr = next
		if curr.hasVal {
			bestLen = matchedLen
			bestVal = curr.val
		}
	}
	if bestLen < 0 {
		return "", 0, false
	}
	return key[:bestLen], bestVal, true
}

func (rt *RadixTrie) PrefixSearch(prefix string) []string {
	curr := rt.root
	rem := prefix
	built := ""
	for len(rem) > 0 {
		var next *radixNode
		for _, ch := range curr.children {
			if ch.prefix[0] == rem[0] {
				next = ch
				break
			}
		}
		if next == nil {
			return nil
		}
		common := lcpLen(next.prefix, rem)
		if common < len(rem) && common < len(next.prefix) {
			return nil
		}
		built += next.prefix
		if common == len(rem) {
			curr = next
			rem = ""
			break
		}
		rem = rem[common:]
		curr = next
	}
	var out []string
	var dfs func(n *radixNode, acc string)
	dfs = func(n *radixNode, acc string) {
		if n.hasVal {
			out = append(out, acc)
		}
		for _, ch := range n.children {
			dfs(ch, acc+ch.prefix)
		}
	}
	dfs(curr, built)
	sort.Strings(out)
	return out
}

// --- Binary Patricia Trie for IPv4 Longest-Prefix Routing ---

type ipNode struct {
	child   [2]*ipNode
	hasHop  bool
	nextHop string
}

type IPv4Router struct {
	root *ipNode
}

func NewIPv4Router() *IPv4Router {
	return &IPv4Router{root: &ipNode{}}
}

func (r *IPv4Router) AddRoute(ip uint32, prefixLen int, nextHop string) {
	curr := r.root
	for i := 0; i < prefixLen; i++ {
		bit := (ip >> (31 - i)) & 1
		if curr.child[bit] == nil {
			curr.child[bit] = &ipNode{}
		}
		curr = curr.child[bit]
	}
	curr.hasHop = true
	curr.nextHop = nextHop
}

func (r *IPv4Router) Lookup(ip uint32) (string, bool) {
	curr := r.root
	best := ""
	found := false
	if curr.hasHop {
		best = curr.nextHop
		found = true
	}
	for i := 0; i < 32; i++ {
		bit := (ip >> (31 - i)) & 1
		if curr.child[bit] == nil {
			break
		}
		curr = curr.child[bit]
		if curr.hasHop {
			best = curr.nextHop
			found = true
		}
	}
	return best, found
}

type cidrRule struct {
	network uint32
	mask    uint32
	plen    int
	hop     string
}

func main() {
	// 1. Test string RadixTrie
	rt := NewRadixTrie()
	words := []string{"romane", "romanus", "romulus", "rubens", "ruber", "rubicon", "rubicundus", "rom", "r", "rubber"}
	ref := make(map[string]int)
	for i, w := range words {
		rt.Insert(w, i+1)
		ref[w] = i + 1
	}
	for w, v := range ref {
		got, ok := rt.Get(w)
		if !ok || got != v {
			panic("radix get mismatch")
		}
	}
	if _, ok := rt.Get("roma"); ok {
		panic("unexpected match for non-existent key")
	}

	// Prefix search verification
	for _, pref := range []string{"rom", "rub", "rubi", "r", "xyz"} {
		got := rt.PrefixSearch(pref)
		var want []string
		for w := range ref {
			if strings.HasPrefix(w, pref) {
				want = append(want, w)
			}
		}
		sort.Strings(want)
		if len(got) != len(want) {
			panic(fmt.Sprintf("prefix %q count mismatch: got %v want %v", pref, got, want))
		}
		for i := range got {
			if got[i] != want[i] {
				panic("prefix search mismatch")
			}
		}
	}

	// Longest prefix match
	if k, v, ok := rt.LongestPrefixMatch("romanesque"); !ok || k != "romane" || v != ref["romane"] {
		panic("LPM mismatch for romanesque")
	}
	if k, _, ok := rt.LongestPrefixMatch("romeo"); !ok || k != "rom" {
		panic("LPM mismatch for romeo")
	}

	// 2. Test IPv4 CIDR Router vs brute-force LPM
	rng := rand.New(rand.NewSource(89))
	router := NewIPv4Router()
	var rules []cidrRule

	// Default route
	router.AddRoute(0, 0, "default")
	rules = append(rules, cidrRule{network: 0, mask: 0, plen: 0, hop: "default"})

	for i := 0; i < 150; i++ {
		plen := rng.Intn(28) + 4
		mask := ^uint32(0) << (32 - plen)
		netIP := rng.Uint32() & mask
		hop := fmt.Sprintf("gw-%d", i)
		router.AddRoute(netIP, plen, hop)
		// Update existing rule with same (netIP, plen) or append
		updated := false
		for j := range rules {
			if rules[j].network == netIP && rules[j].plen == plen {
				rules[j].hop = hop
				updated = true
				break
			}
		}
		if !updated {
			rules = append(rules, cidrRule{network: netIP, mask: mask, plen: plen, hop: hop})
		}
	}

	for q := 0; q < 500; q++ {
		var ip uint32
		if q%2 == 0 {
			// Pick an IP matching a random rule
			r := rules[rng.Intn(len(rules))]
			ip = r.network | (rng.Uint32() & ^r.mask)
		} else {
			ip = rng.Uint32()
		}
		got, ok := router.Lookup(ip)
		bestPlen := -1
		want := ""
		for _, r := range rules {
			if (ip & r.mask) == r.network && r.plen > bestPlen {
				bestPlen = r.plen
				want = r.hop
			}
		}
		if !ok || got != want {
			panic(fmt.Sprintf("IPv4 LPM mismatch for %08x: got %q want %q", ip, got, want))
		}
	}

	fmt.Println("OK: projects/p089_radix_patricia")
}
