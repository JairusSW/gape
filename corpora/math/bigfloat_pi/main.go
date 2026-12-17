package main
import ("fmt"; "math/big")
func main() {
	a := new(big.Float).SetPrec(256).SetFloat64(3.141592653589793)
	b := new(big.Float).SetPrec(256).Mul(a, big.NewFloat(2))
	f, _ := b.Float64()
	if f < 6.28 || f > 6.29 { panic("bigfloat") }
	fmt.Println("OK: math/bigfloat_pi")
}
