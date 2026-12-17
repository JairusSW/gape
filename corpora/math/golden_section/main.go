package main
import ("fmt"; "math")
func main() {
	// Minimize (x - 3)^2 on [0, 10]
	phi := (math.Sqrt(5) - 1) / 2
	a, b := 0.0, 10.0
	f := func(x float64) float64 { return (x - 3) * (x - 3) }
	for i := 0; i < 60; i++ {
		c, d := b-phi*(b-a), a+phi*(b-a)
		if f(c) < f(d) { b = d } else { a = c }
	}
	if math.Abs((a+b)/2-3.0) > 1e-9 { panic("golden") }
	fmt.Println("OK: math/golden_section")
}
