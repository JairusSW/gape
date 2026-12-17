package main
import ("fmt"; "math")
func main() {
	// Integral of sin(x) from 0 to pi = 2.0
	const n = 1000
	h := math.Pi / n
	s := math.Sin(0) + math.Sin(math.Pi)
	for i := 1; i < n; i++ {
		if i%2 == 0 { s += 2 * math.Sin(float64(i)*h) } else { s += 4 * math.Sin(float64(i)*h) }
	}
	if math.Abs(s*h/3-2.0) > 1e-9 { panic("simpson") }
	fmt.Println("OK: math/simpson_integral")
}
