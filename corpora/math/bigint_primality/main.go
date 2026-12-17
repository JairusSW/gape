package main
import ("fmt"; "math/big")
func main() {
	p := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 61), big.NewInt(1)) // M61
	if !p.ProbablyPrime(20) { panic("M61") }
	fmt.Println("OK: math/bigint_primality")
}
