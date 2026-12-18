package main

import "fmt"

type Op byte

const (
	OpPush Op = iota
	OpAdd
	OpSub
	OpMul
	OpDiv
	OpLt
	OpEq
	OpJmp
	OpJmpIfFalse
	OpLoadLocal
	OpStoreLocal
	OpCall
	OpRet
	OpHalt
)

type Instr struct {
	Op  Op
	Arg int
	Aux int // arity for OpCall
}

// FoldConstants optimizes adjacent PUSH PUSH BINOP sequences into a single PUSH.
func FoldConstants(code []Instr) []Instr {
	// Only fold when no jump targets land inside the folded sequence.
	targets := make(map[int]bool)
	for _, ins := range code {
		if ins.Op == OpJmp || ins.Op == OpJmpIfFalse || ins.Op == OpCall {
			targets[ins.Arg] = true
		}
	}
	oldToNew := make([]int, len(code)+1)
	out := make([]Instr, 0, len(code))
	i := 0
	for i < len(code) {
		oldToNew[i] = len(out)
		if i+2 < len(code) &&
			!targets[i+1] && !targets[i+2] &&
			code[i].Op == OpPush && code[i+1].Op == OpPush {
			a, b := code[i].Arg, code[i+1].Arg
			folded := true
			var res int
			switch code[i+2].Op {
			case OpAdd:
				res = a + b
			case OpSub:
				res = a - b
			case OpMul:
				res = a * b
			case OpDiv:
				if b != 0 {
					res = a / b
				} else {
					folded = false
				}
			case OpLt:
				if a < b {
					res = 1
				}
			case OpEq:
				if a == b {
					res = 1
				}
			default:
				folded = false
			}
			if folded {
				oldToNew[i+1] = len(out)
				oldToNew[i+2] = len(out)
				out = append(out, Instr{Op: OpPush, Arg: res})
				i += 3
				continue
			}
		}
		out = append(out, code[i])
		i++
	}
	oldToNew[len(code)] = len(out)
	for idx := range out {
		if out[idx].Op == OpJmp || out[idx].Op == OpJmpIfFalse || out[idx].Op == OpCall {
			out[idx].Arg = oldToNew[out[idx].Arg]
		}
	}
	return out
}

type Frame struct {
	retIP  int
	locals []int
}

type VM struct {
	code   []Instr
	stack  []int
	frames []Frame
	ip     int
}

func NewVM(code []Instr) *VM {
	return &VM{
		code:   code,
		stack:  make([]int, 0, 64),
		frames: []Frame{{retIP: -1, locals: make([]int, 16)}},
	}
}

func (vm *VM) push(v int) { vm.stack = append(vm.stack, v) }
func (vm *VM) pop() int {
	n := len(vm.stack) - 1
	v := vm.stack[n]
	vm.stack = vm.stack[:n]
	return v
}

func (vm *VM) Run() int {
	for vm.ip < len(vm.code) {
		ins := vm.code[vm.ip]
		vm.ip++
		switch ins.Op {
		case OpPush:
			vm.push(ins.Arg)
		case OpAdd:
			b, a := vm.pop(), vm.pop()
			vm.push(a + b)
		case OpSub:
			b, a := vm.pop(), vm.pop()
			vm.push(a - b)
		case OpMul:
			b, a := vm.pop(), vm.pop()
			vm.push(a * b)
		case OpDiv:
			b, a := vm.pop(), vm.pop()
			vm.push(a / b)
		case OpLt:
			b, a := vm.pop(), vm.pop()
			if a < b {
				vm.push(1)
			} else {
				vm.push(0)
			}
		case OpEq:
			b, a := vm.pop(), vm.pop()
			if a == b {
				vm.push(1)
			} else {
				vm.push(0)
			}
		case OpJmp:
			vm.ip = ins.Arg
		case OpJmpIfFalse:
			if vm.pop() == 0 {
				vm.ip = ins.Arg
			}
		case OpLoadLocal:
			f := &vm.frames[len(vm.frames)-1]
			vm.push(f.locals[ins.Arg])
		case OpStoreLocal:
			f := &vm.frames[len(vm.frames)-1]
			f.locals[ins.Arg] = vm.pop()
		case OpCall:
			locals := make([]int, 16)
			for i := ins.Aux - 1; i >= 0; i-- {
				locals[i] = vm.pop()
			}
			vm.frames = append(vm.frames, Frame{retIP: vm.ip, locals: locals})
			vm.ip = ins.Arg
		case OpRet:
			retVal := vm.pop()
			f := vm.frames[len(vm.frames)-1]
			vm.frames = vm.frames[:len(vm.frames)-1]
			vm.push(retVal)
			vm.ip = f.retIP
		case OpHalt:
			return vm.pop()
		default:
			panic(fmt.Sprintf("unknown op: %d", ins.Op))
		}
	}
	return vm.pop()
}

func buildFibProgram(n int) []Instr {
	// main: push n; call fib(1); halt
	// fib(x): if x < 2 return x; else return fib(x-1) + fib(x-2)
	const fibAddr = 3
	return []Instr{
		{Op: OpPush, Arg: n},
		{Op: OpCall, Arg: fibAddr, Aux: 1},
		{Op: OpHalt},
		// fib (addr 3):
		{Op: OpLoadLocal, Arg: 0},
		{Op: OpPush, Arg: 2},
		{Op: OpLt},
		{Op: OpJmpIfFalse, Arg: 9},
		{Op: OpLoadLocal, Arg: 0},
		{Op: OpRet},
		// addr 9:
		{Op: OpLoadLocal, Arg: 0},
		{Op: OpPush, Arg: 1},
		{Op: OpSub},
		{Op: OpCall, Arg: fibAddr, Aux: 1},
		{Op: OpLoadLocal, Arg: 0},
		{Op: OpPush, Arg: 2},
		{Op: OpSub},
		{Op: OpCall, Arg: fibAddr, Aux: 1},
		{Op: OpAdd},
		{Op: OpRet},
	}
}

func buildFactProgram(n int) []Instr {
	const factAddr = 3
	return []Instr{
		{Op: OpPush, Arg: n},
		{Op: OpCall, Arg: factAddr, Aux: 1},
		{Op: OpHalt},
		// fact (addr 3):
		{Op: OpLoadLocal, Arg: 0},
		{Op: OpPush, Arg: 2},
		{Op: OpLt},
		{Op: OpJmpIfFalse, Arg: 9},
		{Op: OpPush, Arg: 1},
		{Op: OpRet},
		// addr 9:
		{Op: OpLoadLocal, Arg: 0},
		{Op: OpLoadLocal, Arg: 0},
		{Op: OpPush, Arg: 1},
		{Op: OpSub},
		{Op: OpCall, Arg: factAddr, Aux: 1},
		{Op: OpMul},
		{Op: OpRet},
	}
}

func main() {
	if got := NewVM(buildFibProgram(12)).Run(); got != 144 {
		panic(fmt.Sprintf("fib(12) = %d, want 144", got))
	}
	if got := NewVM(buildFactProgram(10)).Run(); got != 3628800 {
		panic(fmt.Sprintf("fact(10) = %d, want 3628800", got))
	}

	// Test constant folding with jumps: (6*7) + (100/4) = 42 + 25 = 67
	prog := []Instr{
		{Op: OpPush, Arg: 6},
		{Op: OpPush, Arg: 7},
		{Op: OpMul},
		{Op: OpStoreLocal, Arg: 0},
		{Op: OpPush, Arg: 100},
		{Op: OpPush, Arg: 4},
		{Op: OpDiv},
		{Op: OpLoadLocal, Arg: 0},
		{Op: OpAdd},
		{Op: OpHalt},
	}
	folded := FoldConstants(prog)
	if len(folded) >= len(prog) {
		panic("expected constant folding to shrink bytecode")
	}
	if got := NewVM(folded).Run(); got != 67 {
		panic(fmt.Sprintf("folded expr = %d, want 67", got))
	}
	// Verify folded fib still works
	foldedFib := FoldConstants(buildFibProgram(10))
	if got := NewVM(foldedFib).Run(); got != 55 {
		panic(fmt.Sprintf("folded fib(10) = %d, want 55", got))
	}

	fmt.Println("OK: projects/p001_bytecode_vm")
}
