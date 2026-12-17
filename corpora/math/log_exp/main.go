package main
import ("fmt"; "math")
func main() {
	if math.Abs(math.Log(math.Exp(4.2))-4.2) > 1e-12 || math.Abs(math.Log2(1024)-10) > 1e-12 { panic("log") }
	fmt.Println("OK: math/log_exp")
}
