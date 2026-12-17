package main
import "fmt"
func main() {
	maxSteps := 0
	for n := 1; n <= 500; n++ {
		x, s := n, 0
		for x != 1 { if x%2 == 0 { x /= 2 } else { x = 3*x + 1 }; s++ }
		if s > maxSteps { maxSteps = s }
	}
	if maxSteps != 143 { panic("collatz") }
	fmt.Println("OK: math/collatz_max")
}
