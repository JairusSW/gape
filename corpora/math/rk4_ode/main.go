package main
import ("fmt"; "math")
func main() {
	// dy/dt = y, y(0) = 1 -> y(1) = e
	y, h := 1.0, 0.001
	for i := 0; i < 1000; i++ {
		k1 := y
		k2 := y + 0.5*h*k1
		k3 := y + 0.5*h*k2
		k4 := y + h*k3
		y += (h / 6.0) * (k1 + 2*k2 + 2*k3 + k4)
	}
	if math.Abs(y-math.E) > 1e-9 { panic("rk4") }
	fmt.Println("OK: math/rk4_ode")
}
