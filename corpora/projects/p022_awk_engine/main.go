package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type AWKRule struct {
	Kind    string // "BEGIN", "END", "MATCH"
	Pattern string // "" (always), "/substr/", or "$N op val"
	Actions []string
}

type AWK struct {
	Vars   map[string]float64
	Strs   map[string]string
	Fields []string
	NR     int
	Output []string
}

func NewAWK() *AWK {
	return &AWK{
		Vars: make(map[string]float64),
		Strs: make(map[string]string),
	}
}

func ParseAWK(prog string) []AWKRule {
	var rules []AWKRule
	for i := 0; i < len(prog); {
		for i < len(prog) && (prog[i] == ' ' || prog[i] == '\t' || prog[i] == '\n' || prog[i] == '\r') {
			i++
		}
		if i >= len(prog) {
			break
		}
		open := strings.IndexByte(prog[i:], '{')
		if open < 0 {
			panic("expected { in AWK rule")
		}
		header := strings.TrimSpace(prog[i : i+open])
		i += open + 1
		closeB := strings.IndexByte(prog[i:], '}')
		if closeB < 0 {
			panic("unclosed } in AWK rule")
		}
		body := prog[i : i+closeB]
		i += closeB + 1

		var actions []string
		for _, stmt := range strings.Split(body, ";") {
			stmt = strings.TrimSpace(stmt)
			if stmt != "" {
				actions = append(actions, stmt)
			}
		}
		kind := "MATCH"
		pat := header
		if header == "BEGIN" || header == "END" {
			kind = header
			pat = ""
		}
		rules = append(rules, AWKRule{Kind: kind, Pattern: pat, Actions: actions})
	}
	return rules
}

func (a *AWK) evalStr(expr string) string {
	expr = strings.TrimSpace(expr)
	if len(expr) >= 2 && expr[0] == '"' && expr[len(expr)-1] == '"' {
		return expr[1 : len(expr)-1]
	}
	if strings.HasPrefix(expr, "$") {
		idx, err := strconv.Atoi(expr[1:])
		if err != nil {
			panic(err)
		}
		if idx >= 0 && idx < len(a.Fields) {
			return a.Fields[idx]
		}
		return ""
	}
	if expr == "NR" {
		return strconv.Itoa(a.NR)
	}
	if v, ok := a.Vars[expr]; ok {
		if v == math.Trunc(v) {
			return strconv.FormatInt(int64(v), 10)
		}
		return strconv.FormatFloat(v, 'f', 2, 64)
	}
	if s, ok := a.Strs[expr]; ok {
		return s
	}
	return expr
}

func (a *AWK) evalNum(expr string) float64 {
	expr = strings.TrimSpace(expr)
	// Handle simple binary +, -, *, /
	for _, op := range []string{"+", "-", "*", "/"} {
		if idx := strings.Index(expr, " "+op+" "); idx > 0 {
			l := a.evalNum(expr[:idx])
			r := a.evalNum(expr[idx+3:])
			switch op {
			case "+":
				return l + r
			case "-":
				return l - r
			case "*":
				return l * r
			case "/":
				return l / r
			}
		}
	}
	if expr == "NR" {
		return float64(a.NR)
	}
	if strings.HasPrefix(expr, "$") {
		s := a.evalStr(expr)
		f, _ := strconv.ParseFloat(s, 64)
		return f
	}
	if v, ok := a.Vars[expr]; ok {
		return v
	}
	f, err := strconv.ParseFloat(expr, 64)
	if err != nil {
		return 0
	}
	return f
}

func (a *AWK) matchPattern(pat string) bool {
	if pat == "" {
		return true
	}
	if strings.HasPrefix(pat, "/") && strings.HasSuffix(pat, "/") {
		return strings.Contains(a.Fields[0], pat[1:len(pat)-1])
	}
	for _, op := range []string{"==", "!=", ">=", "<=", ">", "<"} {
		if idx := strings.Index(pat, op); idx > 0 {
			lhs := strings.TrimSpace(pat[:idx])
			rhs := strings.TrimSpace(pat[idx+len(op):])
			if strings.HasPrefix(rhs, "\"") {
				ls, rs := a.evalStr(lhs), a.evalStr(rhs)
				if op == "==" {
					return ls == rs
				}
				return ls != rs
			}
			ln, rn := a.evalNum(lhs), a.evalNum(rhs)
			switch op {
			case "==":
				return ln == rn
			case "!=":
				return ln != rn
			case ">=":
				return ln >= rn
			case "<=":
				return ln <= rn
			case ">":
				return ln > rn
			case "<":
				return ln < rn
			}
		}
	}
	panic("unsupported pattern: " + pat)
}

func (a *AWK) execActions(actions []string) {
	for _, stmt := range actions {
		if strings.HasPrefix(stmt, "print ") {
			args := strings.Split(strings.TrimPrefix(stmt, "print "), ",")
			parts := make([]string, len(args))
			for i, arg := range args {
				parts[i] = a.evalStr(arg)
			}
			a.Output = append(a.Output, strings.Join(parts, " "))
			continue
		}
		if idx := strings.Index(stmt, "+="); idx > 0 {
			name := strings.TrimSpace(stmt[:idx])
			a.Vars[name] += a.evalNum(stmt[idx+2:])
			continue
		}
		if idx := strings.Index(stmt, "="); idx > 0 {
			name := strings.TrimSpace(stmt[:idx])
			rhs := strings.TrimSpace(stmt[idx+1:])
			if strings.HasPrefix(rhs, "\"") {
				a.Strs[name] = a.evalStr(rhs)
			} else {
				a.Vars[name] = a.evalNum(rhs)
			}
			continue
		}
		panic("unsupported action: " + stmt)
	}
}

func (a *AWK) Run(rules []AWKRule, input string) {
	for _, r := range rules {
		if r.Kind == "BEGIN" {
			a.execActions(r.Actions)
		}
	}
	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		a.NR++
		fields := strings.Fields(line)
		a.Fields = append([]string{line}, fields...)
		for _, r := range rules {
			if r.Kind == "MATCH" && a.matchPattern(r.Pattern) {
				a.execActions(r.Actions)
			}
		}
	}
	for _, r := range rules {
		if r.Kind == "END" {
			a.execActions(r.Actions)
		}
	}
}

func main() {
	prog := `
		BEGIN { total = 0; count = 0 }
		/eng/ { total += $3; count += 1 }
		$3 >= 110 { print $1, $3 }
		END { avg = total / count; print "AVG", avg, "TOTAL", total }
	`
	input := `
alice eng 120
bob sales 95
carol eng 100
dave eng 140
eve ops 80
`
	awk := NewAWK()
	awk.Run(ParseAWK(prog), input)

	want := []string{"alice 120", "dave 140", "AVG 120 TOTAL 360"}
	if len(awk.Output) != len(want) {
		panic(fmt.Sprintf("output len mismatch: %v", awk.Output))
	}
	for i := range want {
		if awk.Output[i] != want[i] {
			panic(fmt.Sprintf("line %d = %q, want %q", i, awk.Output[i], want[i]))
		}
	}

	fmt.Println("OK: projects/p022_awk_engine")
}
