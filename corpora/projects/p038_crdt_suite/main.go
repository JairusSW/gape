package main

import (
	"fmt"
	"sort"
)

// 1. G-Counter (Grow-only Counter)
type gCounter map[string]uint64

func (g gCounter) Inc(node string, delta uint64) { g[node] += delta }
func (g gCounter) Value() uint64 {
	var s uint64
	for _, v := range g {
		s += v
	}
	return s
}
func (g gCounter) Merge(o gCounter) gCounter {
	out := make(gCounter, len(g)+len(o))
	for k, v := range g {
		out[k] = v
	}
	for k, v := range o {
		if v > out[k] {
			out[k] = v
		}
	}
	return out
}

// 2. PN-Counter (Positive-Negative Counter)
type pnCounter struct {
	p gCounter
	n gCounter
}

func newPNCounter() pnCounter { return pnCounter{p: make(gCounter), n: make(gCounter)} }
func (c pnCounter) Inc(node string, d uint64) { c.p.Inc(node, d) }
func (c pnCounter) Dec(node string, d uint64) { c.n.Inc(node, d) }
func (c pnCounter) Value() int64              { return int64(c.p.Value()) - int64(c.n.Value()) }
func (c pnCounter) Merge(o pnCounter) pnCounter {
	return pnCounter{p: c.p.Merge(o.p), n: c.n.Merge(o.n)}
}

// 3. G-Set (Grow-only Set)
type gSet map[string]struct{}

func (s gSet) Add(e string)        { s[e] = struct{}{} }
func (s gSet) Has(e string) bool   { _, ok := s[e]; return ok }
func (s gSet) Merge(o gSet) gSet {
	out := make(gSet, len(s)+len(o))
	for k := range s {
		out[k] = struct{}{}
	}
	for k := range o {
		out[k] = struct{}{}
	}
	return out
}

// 4. OR-Set (Observed-Remove Set)
type orSet struct {
	adds map[string]map[string]struct{} // elem -> set of unique tags
	rems map[string]map[string]struct{} // elem -> set of removed tags
	seq  int
}

func newORSet() *orSet {
	return &orSet{
		adds: make(map[string]map[string]struct{}),
		rems: make(map[string]map[string]struct{}),
	}
}

func (s *orSet) Add(node, elem string) {
	s.seq++
	tag := fmt.Sprintf("%s:%d", node, s.seq)
	if s.adds[elem] == nil {
		s.adds[elem] = make(map[string]struct{})
	}
	s.adds[elem][tag] = struct{}{}
}

func (s *orSet) Remove(elem string) {
	if s.rems[elem] == nil {
		s.rems[elem] = make(map[string]struct{})
	}
	for tag := range s.adds[elem] {
		s.rems[elem][tag] = struct{}{}
	}
}

func (s *orSet) Has(elem string) bool {
	for tag := range s.adds[elem] {
		if _, removed := s.rems[elem][tag]; !removed {
			return true
		}
	}
	return false
}

func (s *orSet) Merge(o *orSet) *orSet {
	out := newORSet()
	copyMap := func(dst, src map[string]map[string]struct{}) {
		for e, tags := range src {
			if dst[e] == nil {
				dst[e] = make(map[string]struct{})
			}
			for t := range tags {
				dst[e][t] = struct{}{}
			}
		}
	}
	copyMap(out.adds, s.adds)
	copyMap(out.adds, o.adds)
	copyMap(out.rems, s.rems)
	copyMap(out.rems, o.rems)
	return out
}

// 5. LWW-Element-Set (Last-Writer-Wins Element Set, biased to add on tie)
type lwwSet struct {
	adds map[string]int64
	rems map[string]int64
}

func newLWWSet() *lwwSet {
	return &lwwSet{adds: make(map[string]int64), rems: make(map[string]int64)}
}

func (s *lwwSet) Add(elem string, ts int64) {
	if ts > s.adds[elem] {
		s.adds[elem] = ts
	}
}

func (s *lwwSet) Remove(elem string, ts int64) {
	if ts > s.rems[elem] {
		s.rems[elem] = ts
	}
}

func (s *lwwSet) Has(elem string) bool {
	a, ok := s.adds[elem]
	if !ok {
		return false
	}
	r, rok := s.rems[elem]
	return !rok || a >= r
}

func (s *lwwSet) Merge(o *lwwSet) *lwwSet {
	out := newLWWSet()
	for k, v := range s.adds {
		out.Add(k, v)
	}
	for k, v := range o.adds {
		out.Add(k, v)
	}
	for k, v := range s.rems {
		out.Remove(k, v)
	}
	for k, v := range o.rems {
		out.Remove(k, v)
	}
	return out
}

func (s *lwwSet) Elements() []string {
	var out []string
	for k := range s.adds {
		if s.Has(k) {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func main() {
	// G-Counter commutativity & idempotence
	g1, g2 := gCounter{}, gCounter{}
	g1.Inc("A", 5)
	g1.Inc("B", 2)
	g2.Inc("B", 7)
	g2.Inc("C", 3)
	m12 := g1.Merge(g2)
	m21 := g2.Merge(g1)
	if m12.Value() != 15 || m21.Value() != 15 || m12.Merge(m12).Value() != 15 {
		panic("G-Counter semilattice property violated")
	}

	// PN-Counter
	pn1, pn2 := newPNCounter(), newPNCounter()
	pn1.Inc("A", 10)
	pn1.Dec("A", 3)
	pn2.Inc("B", 4)
	pn2.Dec("B", 8)
	pnm := pn1.Merge(pn2)
	if pnm.Value() != 3 || pn2.Merge(pn1).Value() != 3 {
		panic("PN-Counter merge mismatch")
	}

	// G-Set
	gs1, gs2 := gSet{}, gSet{}
	gs1.Add("x")
	gs2.Add("y")
	gsm := gs1.Merge(gs2)
	if !gsm.Has("x") || !gsm.Has("y") || len(gsm) != 2 {
		panic("G-Set merge mismatch")
	}

	// OR-Set: concurrent add & remove -> add wins!
	o1, o2 := newORSet(), newORSet()
	o1.Add("n1", "item")
	o2 = o2.Merge(o1)
	o2.Remove("item")   // removes n1:1
	o1.Add("n1", "item") // concurrent add n1:2
	om1 := o1.Merge(o2)
	om2 := o2.Merge(o1)
	if !om1.Has("item") || !om2.Has("item") {
		panic("OR-Set add-wins failed")
	}

	// LWW-Element-Set
	l1, l2 := newLWWSet(), newLWWSet()
	l1.Add("a", 10)
	l1.Add("b", 20)
	l2.Remove("a", 15) // newer than 10 -> removed
	l2.Remove("b", 12) // older than 20 -> stays
	l2.Add("c", 5)
	lm1 := l1.Merge(l2)
	lm2 := l2.Merge(l1)
	e1, e2 := lm1.Elements(), lm2.Elements()
	if len(e1) != 2 || e1[0] != "b" || e1[1] != "c" || len(e2) != 2 || e2[0] != "b" || e2[1] != "c" {
		panic(fmt.Sprintf("LWW-Set mismatch: %v vs %v", e1, e2))
	}

	fmt.Println("OK: projects/p038_crdt_suite")
}
