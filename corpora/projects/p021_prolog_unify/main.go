package main

import (
	"fmt"
	"strings"
)

type Term interface {
	termNode()
	String() string
}

type Var struct{ Name string }
type Compound struct {
	Functor string
	Args    []Term
}

func (Var) termNode()      {}
func (Compound) termNode() {}

func (v Var) String() string { return v.Name }
func (c Compound) String() string {
	if len(c.Args) == 0 {
		return c.Functor
	}
	parts := make([]string, len(c.Args))
	for i, a := range c.Args {
		parts[i] = a.String()
	}
	return fmt.Sprintf("%s(%s)", c.Functor, strings.Join(parts, ", "))
}

func atom(s string) Term                  { return Compound{Functor: s} }
func comp(f string, args ...Term) Term    { return Compound{Functor: f, Args: args} }
func v(name string) Term                  { return Var{Name: name} }
func nilList() Term                       { return atom("nil") }
func cons(h, t Term) Term                 { return comp("cons", h, t) }
func listOf(items ...Term) Term {
	res := nilList()
	for i := len(items) - 1; i >= 0; i-- {
		res = cons(items[i], res)
	}
	return res
}

type Subst map[string]Term

func cloneSubst(s Subst) Subst {
	cp := make(Subst, len(s)+1)
	for k, val := range s {
		cp[k] = val
	}
	return cp
}

func walk(t Term, s Subst) Term {
	for {
		vr, ok := t.(Var)
		if !ok {
			return t
		}
		next, bound := s[vr.Name]
		if !bound {
			return vr
		}
		t = next
	}
}

func deepWalk(t Term, s Subst) Term {
	t = walk(t, s)
	if c, ok := t.(Compound); ok {
		args := make([]Term, len(c.Args))
		for i, a := range c.Args {
			args[i] = deepWalk(a, s)
		}
		return Compound{Functor: c.Functor, Args: args}
	}
	return t
}

func unify(a, b Term, s Subst) (Subst, bool) {
	a, b = walk(a, s), walk(b, s)
	if av, ok := a.(Var); ok {
		if bv, ok2 := b.(Var); ok2 && av.Name == bv.Name {
			return s, true
		}
		ns := cloneSubst(s)
		ns[av.Name] = b
		return ns, true
	}
	if bv, ok := b.(Var); ok {
		ns := cloneSubst(s)
		ns[bv.Name] = a
		return ns, true
	}
	ac, aok := a.(Compound)
	bc, bok := b.(Compound)
	if aok && bok && ac.Functor == bc.Functor && len(ac.Args) == len(bc.Args) {
		cur := s
		for i := range ac.Args {
			var ok bool
			cur, ok = unify(ac.Args[i], bc.Args[i], cur)
			if !ok {
				return nil, false
			}
		}
		return cur, true
	}
	return nil, false
}

type Clause struct {
	Head Term
	Body []Term
}

type Engine struct {
	Clauses []Clause
	counter int
}

func (e *Engine) rename(cl Clause) Clause {
	e.counter++
	suffix := fmt.Sprintf("#%d", e.counter)
	var ren func(Term) Term
	ren = func(t Term) Term {
		switch x := t.(type) {
		case Var:
			return Var{Name: x.Name + suffix}
		case Compound:
			args := make([]Term, len(x.Args))
			for i, a := range x.Args {
				args[i] = ren(a)
			}
			return Compound{Functor: x.Functor, Args: args}
		}
		return t
	}
	body := make([]Term, len(cl.Body))
	for i, b := range cl.Body {
		body[i] = ren(b)
	}
	return Clause{Head: ren(cl.Head), Body: body}
}

func (e *Engine) Query(goals []Term) []Subst {
	var solutions []Subst
	var solve func([]Term, Subst)
	solve = func(gs []Term, s Subst) {
		if len(gs) == 0 {
			solutions = append(solutions, s)
			return
		}
		g := gs[0]
		rest := gs[1:]
		for _, cl := range e.Clauses {
			rcl := e.rename(cl)
			if ns, ok := unify(g, rcl.Head, s); ok {
				nextGoals := make([]Term, 0, len(rcl.Body)+len(rest))
				nextGoals = append(nextGoals, rcl.Body...)
				nextGoals = append(nextGoals, rest...)
				solve(nextGoals, ns)
			}
		}
	}
	solve(goals, Subst{})
	return solutions
}

func listToStrings(t Term) []string {
	var out []string
	for {
		c := t.(Compound)
		if c.Functor == "nil" {
			return out
		}
		out = append(out, c.Args[0].String())
		t = c.Args[1]
	}
}

func main() {
	eng := &Engine{
		Clauses: []Clause{
			// Family tree
			{Head: comp("parent", atom("alice"), atom("bob"))},
			{Head: comp("parent", atom("bob"), atom("carol"))},
			{Head: comp("parent", atom("bob"), atom("dave"))},
			{Head: comp("ancestor", v("X"), v("Y")), Body: []Term{comp("parent", v("X"), v("Y"))}},
			{Head: comp("ancestor", v("X"), v("Y")), Body: []Term{comp("parent", v("X"), v("Z")), comp("ancestor", v("Z"), v("Y"))}},
			// List append
			{Head: comp("append", nilList(), v("Ys"), v("Ys"))},
			{Head: comp("append", cons(v("H"), v("T")), v("Ys"), cons(v("H"), v("R"))),
				Body: []Term{comp("append", v("T"), v("Ys"), v("R"))}},
		},
	}

	// Query ancestors of alice
	sols := eng.Query([]Term{comp("ancestor", atom("alice"), v("Who"))})
	var names []string
	for _, s := range sols {
		names = append(names, deepWalk(v("Who"), s).String())
	}
	if len(names) != 3 || names[0] != "bob" || names[1] != "carol" || names[2] != "dave" {
		panic(fmt.Sprintf("ancestors mismatch: %v", names))
	}

	// Query append([a, b], [c, d], Res)
	sols2 := eng.Query([]Term{comp("append", listOf(atom("a"), atom("b")), listOf(atom("c"), atom("d")), v("Res"))})
	if len(sols2) != 1 {
		panic("expected 1 append solution")
	}
	gotList := listToStrings(deepWalk(v("Res"), sols2[0]))
	if strings.Join(gotList, ",") != "a,b,c,d" {
		panic(fmt.Sprintf("append mismatch: %v", gotList))
	}

	// Backtracking split: append(X, Y, [1, 2]) has 3 splits
	sols3 := eng.Query([]Term{comp("append", v("X"), v("Y"), listOf(atom("1"), atom("2")))})
	if len(sols3) != 3 {
		panic(fmt.Sprintf("expected 3 splits, got %d", len(sols3)))
	}

	fmt.Println("OK: projects/p021_prolog_unify")
}
