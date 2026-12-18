package main

import (
	"bytes"
	"fmt"
)

type BFKind byte

const (
	BFAdd BFKind = iota
	BFMove
	BFOut
	BFIn
	BFJz
	BFJnz
	BFClear // cell[p] = 0
	BFMul   // cell[p+offset] += cell[p] * factor; then cell[p] = 0
)

type BFInstr struct {
	Kind   BFKind
	Arg    int
	Offset int
	Factor int
}

func CompileBF(src string) []BFInstr {
	// Pass 1: RLE for +/- and </>
	var ir []BFInstr
	for i := 0; i < len(src); i++ {
		switch src[i] {
		case '+', '-':
			delta := 1
			if src[i] == '-' {
				delta = -1
			}
			if len(ir) > 0 && ir[len(ir)-1].Kind == BFAdd {
				ir[len(ir)-1].Arg += delta
				if ir[len(ir)-1].Arg == 0 {
					ir = ir[:len(ir)-1]
				}
			} else {
				ir = append(ir, BFInstr{Kind: BFAdd, Arg: delta})
			}
		case '>', '<':
			delta := 1
			if src[i] == '<' {
				delta = -1
			}
			if len(ir) > 0 && ir[len(ir)-1].Kind == BFMove {
				ir[len(ir)-1].Arg += delta
				if ir[len(ir)-1].Arg == 0 {
					ir = ir[:len(ir)-1]
				}
			} else {
				ir = append(ir, BFInstr{Kind: BFMove, Arg: delta})
			}
		case '.':
			ir = append(ir, BFInstr{Kind: BFOut})
		case ',':
			ir = append(ir, BFInstr{Kind: BFIn})
		case '[':
			ir = append(ir, BFInstr{Kind: BFJz})
		case ']':
			ir = append(ir, BFInstr{Kind: BFJnz})
		}
	}

	// Pass 2: Optimize clear-loop [-] / [+] and simple copy/mul-loops [- > + <]
	opt := make([]BFInstr, 0, len(ir))
	for i := 0; i < len(ir); {
		// Pattern: [-] or [+]
		if i+2 < len(ir) && ir[i].Kind == BFJz && ir[i+1].Kind == BFAdd && (ir[i+1].Arg == -1 || ir[i+1].Arg == 1) && ir[i+2].Kind == BFJnz {
			opt = append(opt, BFInstr{Kind: BFClear})
			i += 3
			continue
		}
		// Pattern: [ - >k +m <k ] or [ >k +m <k - ]
		if i+5 < len(ir) && ir[i].Kind == BFJz && ir[i+5].Kind == BFJnz {
			// [- >k +m <k]
			if ir[i+1].Kind == BFAdd && ir[i+1].Arg == -1 &&
				ir[i+2].Kind == BFMove && ir[i+3].Kind == BFAdd &&
				ir[i+4].Kind == BFMove && ir[i+4].Arg == -ir[i+2].Arg {
				opt = append(opt, BFInstr{Kind: BFMul, Offset: ir[i+2].Arg, Factor: ir[i+3].Arg})
				i += 6
				continue
			}
			// [>k +m <k -]
			if ir[i+1].Kind == BFMove && ir[i+2].Kind == BFAdd &&
				ir[i+3].Kind == BFMove && ir[i+3].Arg == -ir[i+1].Arg &&
				ir[i+4].Kind == BFAdd && ir[i+4].Arg == -1 {
				opt = append(opt, BFInstr{Kind: BFMul, Offset: ir[i+1].Arg, Factor: ir[i+2].Arg})
				i += 6
				continue
			}
		}
		opt = append(opt, ir[i])
		i++
	}

	// Pass 3: Resolve bracket jumps
	var stack []int
	for i := range opt {
		if opt[i].Kind == BFJz {
			stack = append(stack, i)
		} else if opt[i].Kind == BFJnz {
			if len(stack) == 0 {
				panic("unmatched ]")
			}
			open := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			opt[open].Arg = i
			opt[i].Arg = open
		}
	}
	if len(stack) != 0 {
		panic("unmatched [")
	}
	return opt
}

func RunBF(ir []BFInstr, input []byte) ([]byte, []byte) {
	tape := make([]byte, 30000)
	ptr := 0
	inPos := 0
	var out bytes.Buffer
	for ip := 0; ip < len(ir); ip++ {
		ins := ir[ip]
		switch ins.Kind {
		case BFAdd:
			tape[ptr] = byte(int(tape[ptr]) + ins.Arg)
		case BFMove:
			ptr += ins.Arg
		case BFOut:
			out.WriteByte(tape[ptr])
		case BFIn:
			if inPos < len(input) {
				tape[ptr] = input[inPos]
				inPos++
			} else {
				tape[ptr] = 0
			}
		case BFJz:
			if tape[ptr] == 0 {
				ip = ins.Arg
			}
		case BFJnz:
			if tape[ptr] != 0 {
				ip = ins.Arg
			}
		case BFClear:
			tape[ptr] = 0
		case BFMul:
			if tape[ptr] != 0 {
				tape[ptr+ins.Offset] = byte(int(tape[ptr+ins.Offset]) + int(tape[ptr])*ins.Factor)
				tape[ptr] = 0
			}
		}
	}
	return out.Bytes(), tape
}

func main() {
	helloBF := `++++++++[>++++[>++>+++>+++>+<<<<-]>+>+>->>+[<]<-]>>.>---.+++++++..+++.>>.<-.<.+++.------.--------.>>+.>++.`
	ir := CompileBF(helloBF)
	out, _ := RunBF(ir, nil)
	if string(out) != "Hello World!\n" {
		panic(fmt.Sprintf("hello got %q", string(out)))
	}

	// Verify clear-loop and mul-loop optimizations trigger and produce exact results
	// Cell 0 = 7, multiply by 6 into cell 1 => 42, then add 8 => 50, then clear cell 2
	addMulBF := `+++++++[->++++++<]>++++++++>+++++[-]`
	ir2 := CompileBF(addMulBF)
	hasMul, hasClear := false, false
	for _, ins := range ir2 {
		if ins.Kind == BFMul {
			hasMul = true
		}
		if ins.Kind == BFClear {
			hasClear = true
		}
	}
	if !hasMul || !hasClear {
		panic("expected BFMul and BFClear optimizations")
	}
	_, tape := RunBF(ir2, nil)
	if tape[0] != 0 || tape[1] != 50 || tape[2] != 0 {
		panic(fmt.Sprintf("tape mismatch: %v", tape[:3]))
	}

	// Input addition: read 2 bytes, add them, output
	addInBF := `,>,[<+>-]<.`
	out2, _ := RunBF(CompileBF(addInBF), []byte{19, 23})
	if len(out2) != 1 || out2[0] != 42 {
		panic(fmt.Sprintf("addIn got %v, want [42]", out2))
	}

	fmt.Println("OK: projects/p004_brainfuck_jit_opt")
}
