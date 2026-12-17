package main
import ("fmt"; "math")
func mySqrt(x float64) float64 {
	z := x
	for i := 0; i < 30; i++ { z -= (z*z - x) / (2 * z) }
	return z
}
func main() {
	if math.Abs(mySqrt(2)-math.Sqrt2) > 1e-12 { panic("sqrt") }
	fmt.Println("OK: math/newton_sqrt")
}
