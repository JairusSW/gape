package main
import "fmt"
func main() {
	// RPN evaluator: "3 4 + 2 * 7 /" -> 2
	toks := []string{"3", "4", "+", "2", "*", "7", "/"}
	var st []int
	for _, t := range toks {
		switch t {
		case "+": n := len(st); st[n-2] += st[n-1]; st = st[:n-1]
		case "*": n := len(st); st[n-2] *= st[n-1]; st = st[:n-1]
		case "/": n := len(st); st[n-2] /= st[n-1]; st = st[:n-1]
		default: st = append(st, int(t[0]-'0'))
		}
	}
	if len(st) != 1 || st[0] != 2 { panic("rpn") }
	fmt.Println("OK: algorithms/expr_eval")
}
