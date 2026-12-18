package main

import (
	"fmt"
	"strconv"
	"strings"
)

type PResult struct {
	OK   bool
	Val  any
	Next int
}

type memoKey struct {
	rule string
	pos  int
}

type Packrat struct {
	src  string
	memo map[memoKey]PResult
	hits int
}

func NewPackrat(src string) *Packrat {
	return &Packrat{src: src, memo: make(map[memoKey]PResult)}
}

type Parser func(*Packrat, int) PResult

func Memo(name string, p Parser) Parser {
	return func(pr *Packrat, pos int) PResult {
		k := memoKey{name, pos}
		if res, ok := pr.memo[k]; ok {
			pr.hits++
			return res
		}
		res := p(pr, pos)
		pr.memo[k] = res
		return res
	}
}

func Lit(s string) Parser {
	return func(pr *Packrat, pos int) PResult {
		if strings.HasPrefix(pr.src[pos:], s) {
			return PResult{OK: true, Val: s, Next: pos + len(s)}
		}
		return PResult{}
	}
}

func WS() Parser {
	return func(pr *Packrat, pos int) PResult {
		for pos < len(pr.src) && (pr.src[pos] == ' ' || pr.src[pos] == '\t' || pr.src[pos] == '\n' || pr.src[pos] == '\r') {
			pos++
		}
		return PResult{OK: true, Next: pos}
	}
}

func Seq(ps ...Parser) Parser {
	return func(pr *Packrat, pos int) PResult {
		vals := make([]any, len(ps))
		cur := pos
		for i, p := range ps {
			r := p(pr, cur)
			if !r.OK {
				return PResult{}
			}
			vals[i] = r.Val
			cur = r.Next
		}
		return PResult{OK: true, Val: vals, Next: cur}
	}
}

func Choice(ps ...Parser) Parser {
	return func(pr *Packrat, pos int) PResult {
		for _, p := range ps {
			if r := p(pr, pos); r.OK {
				return r
			}
		}
		return PResult{}
	}
}

func Many(p Parser) Parser {
	return func(pr *Packrat, pos int) PResult {
		var vals []any
		cur := pos
		for {
			r := p(pr, cur)
			if !r.OK || r.Next == cur {
				break
			}
			vals = append(vals, r.Val)
			cur = r.Next
		}
		return PResult{OK: true, Val: vals, Next: cur}
	}
}

func Map(p Parser, fn func(any) any) Parser {
	return func(pr *Packrat, pos int) PResult {
		r := p(pr, pos)
		if !r.OK {
			return r
		}
		r.Val = fn(r.Val)
		return r
	}
}

func buildArithGrammar() Parser {
	var expr, term, factor Parser
	ws := WS()
	tok := func(s string) Parser { return Seq(ws, Lit(s), ws) }

	num := Memo("num", func(pr *Packrat, pos int) PResult {
		pos = ws(pr, pos).Next
		start := pos
		for pos < len(pr.src) && pr.src[pos] >= '0' && pr.src[pos] <= '9' {
			pos++
		}
		if pos == start {
			return PResult{}
		}
		n, _ := strconv.Atoi(pr.src[start:pos])
		return PResult{OK: true, Val: n, Next: ws(pr, pos).Next}
	})

	factor = Memo("factor", Choice(
		Map(Seq(tok("("), func(pr *Packrat, pos int) PResult { return expr(pr, pos) }, tok(")")), func(v any) any {
			return v.([]any)[1]
		}),
		num,
	))

	term = Memo("term", Map(Seq(factor, Many(Seq(Choice(tok("*"), tok("/")), factor))), func(v any) any {
		parts := v.([]any)
		acc := parts[0].(int)
		for _, item := range parts[1].([]any) {
			pair := item.([]any)
			op := pair[0].([]any)[1].(string)
			rhs := pair[1].(int)
			if op == "*" {
				acc *= rhs
			} else {
				acc /= rhs
			}
		}
		return acc
	}))

	expr = Memo("expr", Map(Seq(term, Many(Seq(Choice(tok("+"), tok("-")), term))), func(v any) any {
		parts := v.([]any)
		acc := parts[0].(int)
		for _, item := range parts[1].([]any) {
			pair := item.([]any)
			op := pair[0].([]any)[1].(string)
			rhs := pair[1].(int)
			if op == "+" {
				acc += rhs
			} else {
				acc -= rhs
			}
		}
		return acc
	}))
	return expr
}

func buildJSONGrammar() Parser {
	var jval Parser
	ws := WS()
	tok := func(s string) Parser { return Seq(ws, Lit(s), ws) }

	jstr := Memo("jstr", func(pr *Packrat, pos int) PResult {
		pos = ws(pr, pos).Next
		if pos >= len(pr.src) || pr.src[pos] != '"' {
			return PResult{}
		}
		pos++
		start := pos
		for pos < len(pr.src) && pr.src[pos] != '"' {
			pos++
		}
		if pos >= len(pr.src) {
			return PResult{}
		}
		s := pr.src[start:pos]
		return PResult{OK: true, Val: s, Next: ws(pr, pos+1).Next}
	})

	jnum := Memo("jnum", func(pr *Packrat, pos int) PResult {
		pos = ws(pr, pos).Next
		start := pos
		if pos < len(pr.src) && pr.src[pos] == '-' {
			pos++
		}
		for pos < len(pr.src) && pr.src[pos] >= '0' && pr.src[pos] <= '9' {
			pos++
		}
		if pos == start || (pos == start+1 && pr.src[start] == '-') {
			return PResult{}
		}
		n, _ := strconv.Atoi(pr.src[start:pos])
		return PResult{OK: true, Val: n, Next: ws(pr, pos).Next}
	})

	jbool := Choice(
		Map(tok("true"), func(any) any { return true }),
		Map(tok("false"), func(any) any { return false }),
	)

	valRef := func(pr *Packrat, pos int) PResult { return jval(pr, pos) }

	jarr := Memo("jarr", Choice(
		Map(Seq(tok("["), tok("]")), func(any) any { return []any{} }),
		Map(Seq(tok("["), valRef, Many(Map(Seq(tok(","), valRef), func(v any) any { return v.([]any)[1] })), tok("]")), func(v any) any {
			p := v.([]any)
			out := []any{p[1]}
			out = append(out, p[2].([]any)...)
			return out
		}),
	))

	pair := Map(Seq(jstr, tok(":"), valRef), func(v any) any {
		p := v.([]any)
		return [2]any{p[0], p[2]}
	})

	jobj := Memo("jobj", Choice(
		Map(Seq(tok("{"), tok("}")), func(any) any { return map[string]any{} }),
		Map(Seq(tok("{"), pair, Many(Map(Seq(tok(","), pair), func(v any) any { return v.([]any)[1] })), tok("}")), func(v any) any {
			p := v.([]any)
			m := map[string]any{}
			first := p[1].([2]any)
			m[first[0].(string)] = first[1]
			for _, rest := range p[2].([]any) {
				kv := rest.([2]any)
				m[kv[0].(string)] = kv[1]
			}
			return m
		}),
	))

	jval = Memo("jval", Choice(jobj, jarr, jstr, jnum, jbool))
	return jval
}

func main() {
	arith := buildArithGrammar()
	pr := NewPackrat("10 + 2 * (3 + 4 * 5) - 12 / 3")
	res := arith(pr, 0)
	if !res.OK || res.Next != len(pr.src) || res.Val.(int) != 52 {
		panic(fmt.Sprintf("arith got %+v, want 52", res))
	}

	jsonG := buildJSONGrammar()
	jpr := NewPackrat(`{"ok": true, "nums": [1, -2, 3], "nested": {"k": "v"}}`)
	jres := jsonG(jpr, 0)
	if !jres.OK || jres.Next != len(jpr.src) {
		panic(fmt.Sprintf("json failed: %+v", jres))
	}
	obj := jres.Val.(map[string]any)
	if obj["ok"] != true || len(obj["nums"].([]any)) != 3 || obj["nested"].(map[string]any)["k"] != "v" {
		panic(fmt.Sprintf("json mismatch: %v", obj))
	}

	fmt.Println("OK: projects/p018_peg_parser")
}
