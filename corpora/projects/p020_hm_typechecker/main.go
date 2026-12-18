package main

import (
	"fmt"
	"strings"
)

// Types
type Type interface {
	typeNode()
	String() string
}

type TVar struct {
	ID       int
	Instance Type
}
type TCon struct {
	Name string
	Args []Type
}

func (*TVar) typeNode() {}
func (*TCon) typeNode() {}

func (v *TVar) String() string {
	p := prune(v)
	if p != v {
		return p.String()
	}
	return fmt.Sprintf("t%d", v.ID)
}

func (c *TCon) String() string {
	if c.Name == "->" && len(c.Args) == 2 {
		l := c.Args[0].String()
		if fc, ok := prune(c.Args[0]).(*TCon); ok && fc.Name == "->" {
			l = "(" + l + ")"
		}
		return l + " -> " + c.Args[1].String()
	}
	if len(c.Args) == 0 {
		return c.Name
	}
	parts := make([]string, len(c.Args))
	for i, a := range c.Args {
		parts[i] = a.String()
	}
	return fmt.Sprintf("%s[%s]", c.Name, strings.Join(parts, ", "))
}

func tFun(a, b Type) Type { return &TCon{Name: "->", Args: []Type{a, b}} }
func tInt() Type          { return &TCon{Name: "Int"} }
func tBool() Type         { return &TCon{Name: "Bool"} }
func tPair(a, b Type) Type {
	return &TCon{Name: "Pair", Args: []Type{a, b}}
}

func prune(t Type) Type {
	if v, ok := t.(*TVar); ok && v.Instance != nil {
		v.Instance = prune(v.Instance)
		return v.Instance
	}
	return t
}

func occursIn(v *TVar, t Type) bool {
	t = prune(t)
	switch x := t.(type) {
	case *TVar:
		return x == v
	case *TCon:
		for _, a := range x.Args {
			if occursIn(v, a) {
				return true
			}
		}
	}
	return false
}

func unify(a, b Type) error {
	a, b = prune(a), prune(b)
	if av, ok := a.(*TVar); ok {
		if av == b {
			return nil
		}
		if occursIn(av, b) {
			return fmt.Errorf("occurs check failed: %s in %s", av, b)
		}
		av.Instance = b
		return nil
	}
	if _, ok := b.(*TVar); ok {
		return unify(b, a)
	}
	ac, aok := a.(*TCon)
	bc, bok := b.(*TCon)
	if aok && bok && ac.Name == bc.Name && len(ac.Args) == len(bc.Args) {
		for i := range ac.Args {
			if err := unify(ac.Args[i], bc.Args[i]); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("type mismatch: %s vs %s", a, b)
}

type Scheme struct {
	Vars map[int]bool
	Body Type
}

type Inferer struct {
	nextID int
}

func (inf *Inferer) fresh() *TVar {
	inf.nextID++
	return &TVar{ID: inf.nextID}
}

func freeVars(t Type, out map[int]bool) {
	t = prune(t)
	switch x := t.(type) {
	case *TVar:
		out[x.ID] = true
	case *TCon:
		for _, a := range x.Args {
			freeVars(a, out)
		}
	}
}

func (inf *Inferer) generalize(env map[string]Scheme, t Type) Scheme {
	envFree := make(map[int]bool)
	for _, sc := range env {
		fv := make(map[int]bool)
		freeVars(sc.Body, fv)
		for id := range fv {
			if !sc.Vars[id] {
				envFree[id] = true
			}
		}
	}
	tFree := make(map[int]bool)
	freeVars(t, tFree)
	gen := make(map[int]bool)
	for id := range tFree {
		if !envFree[id] {
			gen[id] = true
		}
	}
	return Scheme{Vars: gen, Body: t}
}

func (inf *Inferer) instantiate(sc Scheme) Type {
	subst := make(map[int]*TVar, len(sc.Vars))
	for id := range sc.Vars {
		subst[id] = inf.fresh()
	}
	var copyT func(Type) Type
	copyT = func(t Type) Type {
		t = prune(t)
		switch x := t.(type) {
		case *TVar:
			if nv, ok := subst[x.ID]; ok {
				return nv
			}
			return x
		case *TCon:
			args := make([]Type, len(x.Args))
			for i, a := range x.Args {
				args[i] = copyT(a)
			}
			return &TCon{Name: x.Name, Args: args}
		}
		return t
	}
	return copyT(sc.Body)
}

// Expressions
type HMExpr interface{ hmExpr() }
type EInt struct{ V int }
type EBool struct{ V bool }
type EVar struct{ Name string }
type ELam struct {
	Param string
	Body  HMExpr
}
type EApp struct {
	Fn, Arg HMExpr
}
type ELet struct {
	Name string
	Val  HMExpr
	Body HMExpr
}

func (EInt) hmExpr()  {}
func (EBool) hmExpr() {}
func (EVar) hmExpr()  {}
func (ELam) hmExpr()  {}
func (EApp) hmExpr()  {}
func (ELet) hmExpr()  {}

func cloneEnv(env map[string]Scheme) map[string]Scheme {
	cp := make(map[string]Scheme, len(env)+1)
	for k, v := range env {
		cp[k] = v
	}
	return cp
}

func (inf *Inferer) infer(e HMExpr, env map[string]Scheme) (Type, error) {
	switch x := e.(type) {
	case EInt:
		return tInt(), nil
	case EBool:
		return tBool(), nil
	case EVar:
		sc, ok := env[x.Name]
		if !ok {
			return nil, fmt.Errorf("unbound var: %s", x.Name)
		}
		return inf.instantiate(sc), nil
	case ELam:
		paramT := inf.fresh()
		nenv := cloneEnv(env)
		nenv[x.Param] = Scheme{Body: paramT}
		bodyT, err := inf.infer(x.Body, nenv)
		if err != nil {
			return nil, err
		}
		return tFun(paramT, bodyT), nil
	case EApp:
		fnT, err := inf.infer(x.Fn, env)
		if err != nil {
			return nil, err
		}
		argT, err := inf.infer(x.Arg, env)
		if err != nil {
			return nil, err
		}
		retT := inf.fresh()
		if err := unify(fnT, tFun(argT, retT)); err != nil {
			return nil, err
		}
		return prune(retT), nil
	case ELet:
		valT, err := inf.infer(x.Val, env)
		if err != nil {
			return nil, err
		}
		nenv := cloneEnv(env)
		nenv[x.Name] = inf.generalize(env, valT)
		return inf.infer(x.Body, nenv)
	}
	panic("unknown expr")
}

func main() {
	inf := &Inferer{}
	a, b := inf.fresh(), inf.fresh()
	env := map[string]Scheme{
		"pair": {Vars: map[int]bool{a.ID: true, b.ID: true}, Body: tFun(a, tFun(b, tPair(a, b)))},
	}

	// Let-polymorphism: let id = \x. x in pair (id 42) (id true) : Pair[Int, Bool]
	polyExpr := ELet{
		Name: "id",
		Val:  ELam{Param: "x", Body: EVar{"x"}},
		Body: EApp{
			Fn:  EApp{Fn: EVar{"pair"}, Arg: EApp{Fn: EVar{"id"}, Arg: EInt{42}}},
			Arg: EApp{Fn: EVar{"id"}, Arg: EBool{true}},
		},
	}
	ty, err := inf.infer(polyExpr, env)
	if err != nil {
		panic(err)
	}
	if ty.String() != "Pair[Int, Bool]" {
		panic("got " + ty.String() + ", want Pair[Int, Bool]")
	}

	// Occurs check failure: \x. x x
	selfApp := ELam{Param: "x", Body: EApp{Fn: EVar{"x"}, Arg: EVar{"x"}}}
	if _, err := inf.infer(selfApp, env); err == nil || !strings.Contains(err.Error(), "occurs check") {
		panic(fmt.Sprintf("expected occurs check error, got %v", err))
	}

	// Type mismatch failure: (\x. pair x 1) applied to ok, then unified with Int -> Bool
	badApp := EApp{Fn: EInt{1}, Arg: EBool{true}}
	if _, err := inf.infer(badApp, env); err == nil {
		panic("expected type error applying Int")
	}

	fmt.Println("OK: projects/p020_hm_typechecker")
}
