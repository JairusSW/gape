package main
import ("fmt"; "math")
func main() {
	b := math.Float64bits(3.5)
	if math.Float64frombits(b) != 3.5 || !math.IsNaN(math.NaN()) || !math.IsInf(math.Inf(1), 1) { panic("fbits") }
	fmt.Println("OK: math/float_bits")
}
