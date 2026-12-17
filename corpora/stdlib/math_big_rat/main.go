package main
import ("fmt"; "math/big")
func main() {
	a := big.NewRat(1, 3)
	b := big.NewRat(1, 6)
	c := new(big.Rat).Add(a, b)
	if c.RatString() != "1/2" { panic(c.RatString()) }
	fmt.Println("OK: stdlib/math_big_rat")
}
