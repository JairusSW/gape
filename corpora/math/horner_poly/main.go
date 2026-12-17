package main
import "fmt"
func main() {
	// 2x^3 - 6x^2 + 2x - 1 at x=3 -> 5
	c := []int{2, -6, 2, -1}
	v := 0
	for _, k := range c { v = v*3 + k }
	if v != 5 { panic("horner") }
	fmt.Println("OK: math/horner_poly")
}
