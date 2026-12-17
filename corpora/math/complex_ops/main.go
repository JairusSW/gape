package main
import ("fmt"; "math/cmplx")
func main() {
	// e^(i*pi) + 1 == 0
	z := cmplx.Exp(complex(0, 3.14159265358979323846)) + 1
	if cmplx.Abs(z) > 1e-12 { panic("euler") }
	fmt.Println("OK: math/complex_ops")
}
