package main
import ("fmt"; "math")
func main() {
	// 2x + y = 5, x + 3y = 10 -> x=1, y=3
	a := [2][3]float64{{2, 1, 5}, {1, 3, 10}}
	f := a[1][0] / a[0][0]
	for j := 0; j < 3; j++ { a[1][j] -= f * a[0][j] }
	y := a[1][2] / a[1][1]
	x := (a[0][2] - a[0][1]*y) / a[0][0]
	if math.Abs(x-1) > 1e-9 || math.Abs(y-3) > 1e-9 { panic("gauss") }
	fmt.Println("OK: math/gaussian_elim")
}
