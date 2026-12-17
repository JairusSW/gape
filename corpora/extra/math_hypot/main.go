package main
import ("fmt"; "math")
func main() {
	if math.Hypot(3, 4) != 5 { panic("hypot") }
	fmt.Println("OK: extra/math_hypot")
}
