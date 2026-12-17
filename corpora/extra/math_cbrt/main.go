package main
import ("fmt"; "math")
func main() {
	if math.Abs(math.Cbrt(27)-3) > 1e-12 { panic("cbrt") }
	fmt.Println("OK: extra/math_cbrt")
}
