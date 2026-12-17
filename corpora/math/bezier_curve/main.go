package main
import ("fmt"; "math")
func main() {
	// Quadratic Bezier at t=0.5 for (0,0),(1,2),(2,0) -> (1,1)
	t := 0.5
	x := (1-t)*(1-t)*0 + 2*(1-t)*t*1 + t*t*2
	y := (1-t)*(1-t)*0 + 2*(1-t)*t*2 + t*t*0
	if math.Abs(x-1) > 1e-9 || math.Abs(y-1) > 1e-9 { panic("bezier") }
	fmt.Println("OK: math/bezier_curve")
}
