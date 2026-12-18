package main

import (
	"fmt"
	"strconv"
	"strings"
)

type LoopFrame struct {
	limit int
	index int
	start int
}

type Forth struct {
	data   []int
	ret    []int
	loops  []LoopFrame
	dict   map[string][]string
	output []int
}

func NewForth() *Forth {
	return &Forth{dict: make(map[string][]string)}
}

func (f *Forth) push(v int) { f.data = append(f.data, v) }
func (f *Forth) pop() int {
	n := len(f.data) - 1
	v := f.data[n]
	f.data = f.data[:n]
	return v
}

func (f *Forth) Eval(src string) {
	tokens := strings.Fields(src)
	f.execTokens(tokens)
}

func (f *Forth) execTokens(tokens []string) {
	for ip := 0; ip < len(tokens); ip++ {
		tok := strings.ToUpper(tokens[ip])
		switch tok {
		case ":":
			ip++
			name := strings.ToUpper(tokens[ip])
			ip++
			var body []string
			for ip < len(tokens) && tokens[ip] != ";" {
				body = append(body, tokens[ip])
				ip++
			}
			f.dict[name] = body
		case "IF":
			cond := f.pop()
			if cond == 0 {
				depth := 1
				for ip+1 < len(tokens) && depth > 0 {
					ip++
					t := strings.ToUpper(tokens[ip])
					if t == "IF" {
						depth++
					} else if t == "THEN" {
						depth--
					} else if t == "ELSE" && depth == 1 {
						break
					}
				}
			}
		case "ELSE":
			depth := 1
			for ip+1 < len(tokens) && depth > 0 {
				ip++
				t := strings.ToUpper(tokens[ip])
				if t == "IF" {
					depth++
				} else if t == "THEN" {
					depth--
				}
			}
		case "THEN":
			// no-op
		case "DO":
			idx := f.pop()
			lim := f.pop()
			f.loops = append(f.loops, LoopFrame{limit: lim, index: idx, start: ip})
		case "LOOP":
			top := &f.loops[len(f.loops)-1]
			top.index++
			if top.index < top.limit {
				ip = top.start
			} else {
				f.loops = f.loops[:len(f.loops)-1]
			}
		case "I":
			f.push(f.loops[len(f.loops)-1].index)
		case ">R":
			f.ret = append(f.ret, f.pop())
		case "R>":
			n := len(f.ret) - 1
			v := f.ret[n]
			f.ret = f.ret[:n]
			f.push(v)
		case "+":
			b, a := f.pop(), f.pop()
			f.push(a + b)
		case "-":
			b, a := f.pop(), f.pop()
			f.push(a - b)
		case "*":
			b, a := f.pop(), f.pop()
			f.push(a * b)
		case "/":
			b, a := f.pop(), f.pop()
			f.push(a / b)
		case "MOD":
			b, a := f.pop(), f.pop()
			f.push(a % b)
		case "=":
			b, a := f.pop(), f.pop()
			if a == b {
				f.push(-1)
			} else {
				f.push(0)
			}
		case "<":
			b, a := f.pop(), f.pop()
			if a < b {
				f.push(-1)
			} else {
				f.push(0)
			}
		case ">":
			b, a := f.pop(), f.pop()
			if a > b {
				f.push(-1)
			} else {
				f.push(0)
			}
		case "DUP":
			v := f.data[len(f.data)-1]
			f.push(v)
		case "DROP":
			f.pop()
		case "SWAP":
			n := len(f.data)
			f.data[n-1], f.data[n-2] = f.data[n-2], f.data[n-1]
		case "OVER":
			n := len(f.data)
			f.push(f.data[n-2])
		case "ROT":
			c, b, a := f.pop(), f.pop(), f.pop()
			f.push(b)
			f.push(c)
			f.push(a)
		case ".":
			f.output = append(f.output, f.pop())
		default:
			if body, ok := f.dict[tok]; ok {
				f.execTokens(body)
			} else if n, err := strconv.Atoi(tok); err == nil {
				f.push(n)
			} else {
				panic("unknown word: " + tok)
			}
		}
	}
}

func main() {
	f := NewForth()

	// Colon definitions, IF/ELSE/THEN, return stack
	f.Eval(`
		: SQUARE DUP * ;
		: ABS DUP 0 < IF 0 SWAP - THEN ;
		: MAX 2DUP ;
		: MAX2 OVER OVER < IF SWAP THEN DROP ;
		-7 ABS SQUARE .
		12 25 MAX2 .
		30 10 MAX2 .
	`)
	if len(f.output) != 3 || f.output[0] != 49 || f.output[1] != 25 || f.output[2] != 30 {
		panic(fmt.Sprintf("unexpected output: %v", f.output))
	}

	// DO/LOOP sum 1..100 = 5050
	f.Eval(`
		: SUM100 0 101 1 DO I + LOOP ;
		SUM100
	`)
	if got := f.pop(); got != 5050 {
		panic(fmt.Sprintf("SUM100 = %d, want 5050", got))
	}

	// Return stack manipulation + factorial via DO/LOOP
	f.Eval(`
		: FACT 1 SWAP 1 + 1 DO I * LOOP ;
		8 FACT
	`)
	if got := f.pop(); got != 40320 {
		panic(fmt.Sprintf("8! = %d, want 40320", got))
	}

	// Return stack round-trip: ( a b -- a b a )
	f.Eval(`10 20 >R DUP R> SWAP`)
	a, b, c := f.pop(), f.pop(), f.pop()
	if a != 10 || b != 20 || c != 10 {
		panic(fmt.Sprintf("ret stack mismatch: %d %d %d", c, b, a))
	}

	fmt.Println("OK: projects/p003_forth_interp")
}
