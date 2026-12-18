package main

import (
	"fmt"
	"strconv"
	"strings"
)

type ValKind int

const (
	ValInt ValKind = iota
	ValBool
	ValSym
	ValList
	ValFn
	ValBuiltin
)

type Val struct {
	Kind    ValKind
	Int     int64
	Bool    bool
	Sym     string
	List    []Val
	Params  []string
	Body    *Val
	Env     *Env
	Builtin func([]Val) Val
}

type Env struct {
	vars   map[string]Val
	parent *Env
}

func NewEnv(parent *Env) *Env {
	return &Env{vars: make(map[string]Val), parent: parent}
}

func (e *Env) Get(name string) (Val, bool) {
	for cur := e; cur != nil; cur = cur.parent {
		if v, ok := cur.vars[name]; ok {
			return v, true
		}
	}
	return Val{}, false
}

func (e *Env) Set(name string, v Val) {
	e.vars[name] = v
}

func tokenize(src string) []string {
	src = strings.ReplaceAll(src, "(", " ( ")
	src = strings.ReplaceAll(src, ")", " ) ")
	return strings.Fields(src)
}

func parseTokens(tokens []string, pos *int) Val {
	if *pos >= len(tokens) {
		panic("unexpected EOF")
	}
	tok := tokens[*pos]
	*pos++
	if tok == "(" {
		var items []Val
		for *pos < len(tokens) && tokens[*pos] != ")" {
			items = append(items, parseTokens(tokens, pos))
		}
		if *pos >= len(tokens) {
			panic("missing )")
		}
		*pos++
		return Val{Kind: ValList, List: items}
	}
	if tok == ")" {
		panic("unexpected )")
	}
	if tok == "#t" {
		return Val{Kind: ValBool, Bool: true}
	}
	if tok == "#f" {
		return Val{Kind: ValBool, Bool: false}
	}
	if n, err := strconv.ParseInt(tok, 10, 64); err == nil {
		return Val{Kind: ValInt, Int: n}
	}
	return Val{Kind: ValSym, Sym: tok}
}

func parseAll(src string) []Val {
	tokens := tokenize(src)
	pos := 0
	var out []Val
	for pos < len(tokens) {
		out = append(out, parseTokens(tokens, &pos))
	}
	return out
}

func isTruthy(v Val) bool {
	if v.Kind == ValBool {
		return v.Bool
	}
	return true
}

func eval(expr Val, env *Env) Val {
	switch expr.Kind {
	case ValInt, ValBool, ValFn, ValBuiltin:
		return expr
	case ValSym:
		v, ok := env.Get(expr.Sym)
		if !ok {
			panic("unbound symbol: " + expr.Sym)
		}
		return v
	case ValList:
		if len(expr.List) == 0 {
			return expr
		}
		head := expr.List[0]
		if head.Kind == ValSym {
			switch head.Sym {
			case "quote":
				return expr.List[1]
			case "if":
				cond := eval(expr.List[1], env)
				if isTruthy(cond) {
					return eval(expr.List[2], env)
				}
				return eval(expr.List[3], env)
			case "define":
				if expr.List[1].Kind == ValList {
					sig := expr.List[1].List
					name := sig[0].Sym
					params := make([]string, len(sig)-1)
					for i := 1; i < len(sig); i++ {
						params[i-1] = sig[i].Sym
					}
					body := expr.List[2]
					fn := Val{Kind: ValFn, Params: params, Body: &body, Env: env}
					env.Set(name, fn)
					return fn
				}
				name := expr.List[1].Sym
				val := eval(expr.List[2], env)
				env.Set(name, val)
				return val
			case "lambda":
				paramList := expr.List[1].List
				params := make([]string, len(paramList))
				for i, p := range paramList {
					params[i] = p.Sym
				}
				body := expr.List[2]
				return Val{Kind: ValFn, Params: params, Body: &body, Env: env}
			case "let":
				child := NewEnv(env)
				for _, b := range expr.List[1].List {
					child.Set(b.List[0].Sym, eval(b.List[1], env))
				}
				return eval(expr.List[2], child)
			case "begin":
				var last Val
				for _, sub := range expr.List[1:] {
					last = eval(sub, env)
				}
				return last
			}
		}
		fn := eval(head, env)
		args := make([]Val, len(expr.List)-1)
		for i, a := range expr.List[1:] {
			args[i] = eval(a, env)
		}
		if fn.Kind == ValBuiltin {
			return fn.Builtin(args)
		}
		if fn.Kind == ValFn {
			if len(args) != len(fn.Params) {
				panic("arity mismatch")
			}
			callEnv := NewEnv(fn.Env)
			for i, p := range fn.Params {
				callEnv.Set(p, args[i])
			}
			return eval(*fn.Body, callEnv)
		}
		panic("not callable")
	}
	panic("unknown expr")
}

func standardEnv() *Env {
	e := NewEnv(nil)
	e.Set("+", Val{Kind: ValBuiltin, Builtin: func(a []Val) Val {
		var s int64
		for _, v := range a {
			s += v.Int
		}
		return Val{Kind: ValInt, Int: s}
	}})
	e.Set("-", Val{Kind: ValBuiltin, Builtin: func(a []Val) Val {
		if len(a) == 1 {
			return Val{Kind: ValInt, Int: -a[0].Int}
		}
		s := a[0].Int
		for _, v := range a[1:] {
			s -= v.Int
		}
		return Val{Kind: ValInt, Int: s}
	}})
	e.Set("*", Val{Kind: ValBuiltin, Builtin: func(a []Val) Val {
		var s int64 = 1
		for _, v := range a {
			s *= v.Int
		}
		return Val{Kind: ValInt, Int: s}
	}})
	e.Set("=", Val{Kind: ValBuiltin, Builtin: func(a []Val) Val {
		return Val{Kind: ValBool, Bool: a[0].Int == a[1].Int}
	}})
	e.Set("<", Val{Kind: ValBuiltin, Builtin: func(a []Val) Val {
		return Val{Kind: ValBool, Bool: a[0].Int < a[1].Int}
	}})
	e.Set("list", Val{Kind: ValBuiltin, Builtin: func(a []Val) Val {
		cp := make([]Val, len(a))
		copy(cp, a)
		return Val{Kind: ValList, List: cp}
	}})
	e.Set("car", Val{Kind: ValBuiltin, Builtin: func(a []Val) Val { return a[0].List[0] }})
	e.Set("cdr", Val{Kind: ValBuiltin, Builtin: func(a []Val) Val {
		return Val{Kind: ValList, List: a[0].List[1:]}
	}})
	e.Set("cons", Val{Kind: ValBuiltin, Builtin: func(a []Val) Val {
		out := make([]Val, 1+len(a[1].List))
		out[0] = a[0]
		copy(out[1:], a[1].List)
		return Val{Kind: ValList, List: out}
	}})
	e.Set("null?", Val{Kind: ValBuiltin, Builtin: func(a []Val) Val {
		return Val{Kind: ValBool, Bool: len(a[0].List) == 0}
	}})
	return e
}

func run(src string, env *Env) Val {
	var last Val
	for _, expr := range parseAll(src) {
		last = eval(expr, env)
	}
	return last
}

func main() {
	env := standardEnv()

	// Lexical closure test
	res := run(`
		(define (make-adder x) (lambda (y) (+ x y)))
		(define add10 (make-adder 10))
		(let ((x 999)) (add10 32))
	`, env)
	if res.Kind != ValInt || res.Int != 42 {
		panic(fmt.Sprintf("closure got %v, want 42", res))
	}

	// Recursive fib
	res = run(`
		(define (fib n)
			(if (< n 2) n (+ (fib (- n 1)) (fib (- n 2)))))
		(fib 11)
	`, env)
	if res.Int != 89 {
		panic(fmt.Sprintf("fib(11) = %d, want 89", res.Int))
	}

	// Higher-order map & sum over lists
	res = run(`
		(define (map f xs)
			(if (null? xs) (list) (cons (f (car xs)) (map f (cdr xs)))))
		(define (sum xs)
			(if (null? xs) 0 (+ (car xs) (sum (cdr xs)))))
		(sum (map (lambda (n) (* n n)) (list 1 2 3 4 5)))
	`, env)
	if res.Int != 55 {
		panic(fmt.Sprintf("sum of squares = %d, want 55", res.Int))
	}

	fmt.Println("OK: projects/p002_lisp_interp")
}
