package main
import "fmt"
func fibGen() func() int {
	a, b := 0, 1
	return func() int { a, b = b, a+b; return a }
}
func main() {
	f := fibGen()
	var last int
	for i := 0; i < 15; i++ { last = f() }
	if last != 610 { panic("fib") }
	fmt.Println("OK: basic/closures")
}
