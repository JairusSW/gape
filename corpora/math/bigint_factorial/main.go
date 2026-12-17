package main
import ("fmt"; "math/big")
func main() {
	f := big.NewInt(1)
	for i := int64(2); i <= 50; i++ { f.Mul(f, big.NewInt(i)) }
	if len(f.String()) != 65 { panic("50!") }
	fmt.Println("OK: math/bigint_factorial")
}
