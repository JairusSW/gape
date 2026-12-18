package main

import (
	"fmt"
	"sort"
	"strings"
)

type matcher struct {
	any   bool
	chars [128]bool
}

func (m matcher) match(b byte) bool {
	if m.any {
		return b != '\n'
	}
	return b < 128 && m.chars[b]
}

type nfaEdge struct {
	eps bool
	m   matcher
	to  int
}

type nfa struct {
	states [][]nfaEdge
	start  int
	accept int
}

func (n *nfa) newState() int {
	n.states = append(n.states, nil)
	return len(n.states) - 1
}

func (n *nfa) addEps(from, to int) {
	n.states[from] = append(n.states[from], nfaEdge{eps: true, to: to})
}

func (n *nfa) addMatch(from, to int, m matcher) {
	n.states[from] = append(n.states[from], nfaEdge{m: m, to: to})
}

type frag struct{ start, end int }

type reParser struct {
	src string
	pos int
	nfa *nfa
}

func (p *reParser) parseAlt() frag {
	left := p.parseConcat()
	for p.pos < len(p.src) && p.src[p.pos] == '|' {
		p.pos++
		right := p.parseConcat()
		s := p.nfa.newState()
		e := p.nfa.newState()
		p.nfa.addEps(s, left.start)
		p.nfa.addEps(s, right.start)
		p.nfa.addEps(left.end, e)
		p.nfa.addEps(right.end, e)
		left = frag{s, e}
	}
	return left
}

func (p *reParser) parseConcat() frag {
	var parts []frag
	for p.pos < len(p.src) && p.src[p.pos] != ')' && p.src[p.pos] != '|' {
		parts = append(parts, p.parseQuant())
	}
	if len(parts) == 0 {
		s := p.nfa.newState()
		return frag{s, s}
	}
	cur := parts[0]
	for _, next := range parts[1:] {
		p.nfa.addEps(cur.end, next.start)
		cur.end = next.end
	}
	return cur
}

func (p *reParser) parseQuant() frag {
	f := p.parseAtom()
	for p.pos < len(p.src) {
		ch := p.src[p.pos]
		if ch != '*' && ch != '+' && ch != '?' {
			break
		}
		p.pos++
		s := p.nfa.newState()
		e := p.nfa.newState()
		p.nfa.addEps(s, f.start)
		p.nfa.addEps(f.end, e)
		if ch == '*' || ch == '?' {
			p.nfa.addEps(s, e)
		}
		if ch == '*' || ch == '+' {
			p.nfa.addEps(f.end, f.start)
		}
		f = frag{s, e}
	}
	return f
}

func (p *reParser) parseAtom() frag {
	ch := p.src[p.pos]
	if ch == '(' {
		p.pos++
		f := p.parseAlt()
		if p.pos >= len(p.src) || p.src[p.pos] != ')' {
			panic("unclosed (")
		}
		p.pos++
		return f
	}
	var m matcher
	if ch == '.' {
		p.pos++
		m.any = true
	} else if ch == '[' {
		p.pos++
		neg := false
		if p.pos < len(p.src) && p.src[p.pos] == '^' {
			neg = true
			p.pos++
		}
		for p.pos < len(p.src) && p.src[p.pos] != ']' {
			c1 := p.src[p.pos]
			p.pos++
			if p.pos+1 < len(p.src) && p.src[p.pos] == '-' && p.src[p.pos+1] != ']' {
				p.pos++
				c2 := p.src[p.pos]
				p.pos++
				for c := c1; c <= c2; c++ {
					m.chars[c] = true
				}
			} else {
				m.chars[c1] = true
			}
		}
		if p.pos >= len(p.src) || p.src[p.pos] != ']' {
			panic("unclosed [")
		}
		p.pos++
		if neg {
			for i := 0; i < 128; i++ {
				m.chars[i] = !m.chars[i]
			}
		}
	} else {
		p.pos++
		m.chars[ch] = true
	}
	s := p.nfa.newState()
	e := p.nfa.newState()
	p.nfa.addMatch(s, e, m)
	return frag{s, e}
}

type dfa struct {
	trans  [][128]int
	accept []bool
}

func compileDFA(pattern string) *dfa {
	n := &nfa{}
	p := &reParser{src: pattern, nfa: n}
	f := p.parseAlt()
	n.start, n.accept = f.start, f.end

	epsClosure := func(seeds []int) []int {
		seen := make(map[int]bool)
		stack := append([]int(nil), seeds...)
		for _, s := range seeds {
			seen[s] = true
		}
		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, edge := range n.states[cur] {
				if edge.eps && !seen[edge.to] {
					seen[edge.to] = true
					stack = append(stack, edge.to)
				}
			}
		}
		res := make([]int, 0, len(seen))
		for s := range seen {
			res = append(res, s)
		}
		sort.Ints(res)
		return res
	}

	keyOf := func(set []int) string {
		var sb strings.Builder
		for i, s := range set {
			if i > 0 {
				sb.WriteByte(',')
			}
			fmt.Fprintf(&sb, "%d", s)
		}
		return sb.String()
	}

	d := &dfa{}
	idByKey := make(map[string]int)
	var queue [][]int

	addSet := func(set []int) int {
		k := keyOf(set)
		if id, ok := idByKey[k]; ok {
			return id
		}
		id := len(d.trans)
		idByKey[k] = id
		var row [128]int
		for i := range row {
			row[i] = -1
		}
		d.trans = append(d.trans, row)
		acc := false
		for _, s := range set {
			if s == n.accept {
				acc = true
				break
			}
		}
		d.accept = append(d.accept, acc)
		queue = append(queue, set)
		return id
	}

	startSet := epsClosure([]int{n.start})
	addSet(startSet)

	for head := 0; head < len(queue); head++ {
		curSet := queue[head]
		for b := byte(0); b < 128; b++ {
			var next []int
			for _, s := range curSet {
				for _, edge := range n.states[s] {
					if !edge.eps && edge.m.match(b) {
						next = append(next, edge.to)
					}
				}
			}
			if len(next) == 0 {
				continue
			}
			closed := epsClosure(next)
			d.trans[head][b] = addSet(closed)
		}
	}
	return d
}

func (d *dfa) Match(s string) bool {
	state := 0
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b >= 128 {
			return false
		}
		state = d.trans[state][b]
		if state < 0 {
			return false
		}
	}
	return d.accept[state]
}

func assertMatch(re *dfa, input string, want bool) {
	if got := re.Match(input); got != want {
		panic(fmt.Sprintf("match(%q) = %v, want %v", input, got, want))
	}
}

func main() {
	id := compileDFA("[a-zA-Z_][a-zA-Z0-9_]*")
	assertMatch(id, "foo_bar123", true)
	assertMatch(id, "9invalid", false)
	assertMatch(id, "", false)

	alt := compileDFA("(cat|dog)+s?")
	assertMatch(alt, "cat", true)
	assertMatch(alt, "dogcats", true)
	assertMatch(alt, "catdogdog", true)
	assertMatch(alt, "bird", false)

	dot := compileDFA("a.+b")
	assertMatch(dot, "axxxb", true)
	assertMatch(dot, "ab", false)
	assertMatch(dot, "a\nb", false)

	neg := compileDFA("[^0-9]+")
	assertMatch(neg, "hello", true)
	assertMatch(neg, "hi3", false)

	fmt.Println("OK: projects/p006_regex_nfa_dfa")
}
