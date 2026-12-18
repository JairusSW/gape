package main

import (
	"fmt"
	"strconv"
	"strings"
)

type SExpr struct {
	Atom string
	List []SExpr
}

func parseSExpr(src string) SExpr {
	src = strings.ReplaceAll(src, "(", " ( ")
	src = strings.ReplaceAll(src, ")", " ) ")
	toks := strings.Fields(src)
	pos := 0
	var read func() SExpr
	read = func() SExpr {
		t := toks[pos]
		pos++
		if t == "(" {
			var list []SExpr
			for toks[pos] != ")" {
				list = append(list, read())
			}
			pos++
			return SExpr{List: list}
		}
		return SExpr{Atom: t}
	}
	return read()
}

type ROp byte

const (
	RLoadImm ROp = iota
	RMov
	RAdd
	RSub
	RMul
	RDiv
	RLt
	RJmp
	RJz
)

type RInstr struct {
	Op       ROp
	Dst      int
	Src1     int
	Src2     int
	Imm      int
	TargetIP int
}

type Compiler struct {
	code    []RInstr
	nextReg int
	vars    map[string]int
}

func (c *Compiler) allocReg() int {
	r := c.nextReg
	c.nextReg++
	return r
}

func (c *Compiler) compile(e SExpr) int {
	if len(e.List) == 0 {
		if n, err := strconv.Atoi(e.Atom); err == nil {
			dst := c.allocReg()
			c.code = append(c.code, RInstr{Op: RLoadImm, Dst: dst, Imm: n})
			return dst
		}
		r, ok := c.vars[e.Atom]
		if !ok {
			panic("unbound var: " + e.Atom)
		}
		return r
	}
	op := e.List[0].Atom
	switch op {
	case "+", "-", "*", "/", "<":
		r1 := c.compile(e.List[1])
		r2 := c.compile(e.List[2])
		dst := c.allocReg()
		var rop ROp
		switch op {
		case "+":
			rop = RAdd
		case "-":
			rop = RSub
		case "*":
			rop = RMul
		case "/":
			rop = RDiv
		case "<":
			rop = RLt
		}
		c.code = append(c.code, RInstr{Op: rop, Dst: dst, Src1: r1, Src2: r2})
		return dst
	case "let":
		// (let ((x 10) (y 20)) body)
		saved := make(map[string]int, len(c.vars))
		for k, v := range c.vars {
			saved[k] = v
		}
		for _, bind := range e.List[1].List {
			name := bind.List[0].Atom
			reg := c.compile(bind.List[1])
			c.vars[name] = reg
		}
		res := c.compile(e.List[2])
		c.vars = saved
		return res
	case "if":
		// (if cond then else)
		condReg := c.compile(e.List[1])
		dst := c.allocReg()
		jzIdx := len(c.code)
		c.code = append(c.code, RInstr{Op: RJz, Src1: condReg})
		thenReg := c.compile(e.List[2])
		c.code = append(c.code, RInstr{Op: RMov, Dst: dst, Src1: thenReg})
		jmpIdx := len(c.code)
		c.code = append(c.code, RInstr{Op: RJmp})
		c.code[jzIdx].TargetIP = len(c.code)
		elseReg := c.compile(e.List[3])
		c.code = append(c.code, RInstr{Op: RMov, Dst: dst, Src1: elseReg})
		c.code[jmpIdx].TargetIP = len(c.code)
		return dst
	case "begin":
		var last int
		for _, sub := range e.List[1:] {
			last = c.compile(sub)
		}
		return last
	case "set!":
		name := e.List[1].Atom
		valReg := c.compile(e.List[2])
		dst := c.vars[name]
		c.code = append(c.code, RInstr{Op: RMov, Dst: dst, Src1: valReg})
		return dst
	case "while":
		// (while cond body)
		loopStart := len(c.code)
		condReg := c.compile(e.List[1])
		jzIdx := len(c.code)
		c.code = append(c.code, RInstr{Op: RJz, Src1: condReg})
		c.compile(e.List[2])
		c.code = append(c.code, RInstr{Op: RJmp, TargetIP: loopStart})
		c.code[jzIdx].TargetIP = len(c.code)
		zero := c.allocReg()
		c.code = append(c.code, RInstr{Op: RLoadImm, Dst: zero, Imm: 0})
		return zero
	}
	panic("unknown form: " + op)
}

func runRegVM(code []RInstr, numRegs int, resReg int) int {
	regs := make([]int, numRegs)
	for ip := 0; ip < len(code); {
		ins := code[ip]
		ip++
		switch ins.Op {
		case RLoadImm:
			regs[ins.Dst] = ins.Imm
		case RMov:
			regs[ins.Dst] = regs[ins.Src1]
		case RAdd:
			regs[ins.Dst] = regs[ins.Src1] + regs[ins.Src2]
		case RSub:
			regs[ins.Dst] = regs[ins.Src1] - regs[ins.Src2]
		case RMul:
			regs[ins.Dst] = regs[ins.Src1] * regs[ins.Src2]
		case RDiv:
			regs[ins.Dst] = regs[ins.Src1] / regs[ins.Src2]
		case RLt:
			if regs[ins.Src1] < regs[ins.Src2] {
				regs[ins.Dst] = 1
			} else {
				regs[ins.Dst] = 0
			}
		case RJmp:
			ip = ins.TargetIP
		case RJz:
			if regs[ins.Src1] == 0 {
				ip = ins.TargetIP
			}
		}
	}
	return regs[resReg]
}

func evalProgram(src string) int {
	c := &Compiler{vars: make(map[string]int)}
	resReg := c.compile(parseSExpr(src))
	return runRegVM(c.code, c.nextReg, resReg)
}

func main() {
	// Nested arithmetic & conditionals
	v1 := evalProgram(`(let ((a 7) (b 6)) (if (< a b) (* a 10) (+ (* a b) (- a b))))`)
	if v1 != 43 {
		panic(fmt.Sprintf("v1 = %d, want 43", v1))
	}

	// Imperative while loop: sum of 1..20 = 210
	v2 := evalProgram(`
		(let ((i 1) (acc 0))
			(begin
				(while (< i 21)
					(begin
						(set! acc (+ acc i))
						(set! i (+ i 1))))
				acc))
	`)
	if v2 != 210 {
		panic(fmt.Sprintf("v2 = %d, want 210", v2))
	}

	fmt.Println("OK: projects/p017_sexpr_compiler")
}
