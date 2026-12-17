package main
import ("fmt"; "math")
func main() {
	xs := []float64{1, 2, 3, 4, 5}
	ys := []float64{3, 5, 7, 9, 11} // y = 2x + 1
	var sx, sy, sxx, sxy float64
	for i := range xs { sx += xs[i]; sy += ys[i]; sxx += xs[i] * xs[i]; sxy += xs[i] * ys[i] }
	n := float64(len(xs))
	m := (n*sxy - sx*sy) / (n*sxx - sx*sx)
	b := (sy - m*sx) / n
	if math.Abs(m-2) > 1e-9 || math.Abs(b-1) > 1e-9 { panic("linreg") }
	fmt.Println("OK: math/linear_regression")
}
