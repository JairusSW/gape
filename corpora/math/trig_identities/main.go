package main
import ("fmt"; "math")
func main() {
	for i := 0; i < 100; i++ {
		x := float64(i) * 0.1
		if math.Abs(math.Sin(x)*math.Sin(x)+math.Cos(x)*math.Cos(x)-1.0) > 1e-12 { panic("trig") }
	}
	fmt.Println("OK: math/trig_identities")
}
