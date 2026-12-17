package main
import ("fmt"; "math/rand/v2")
func main() {
	r := rand.New(rand.NewPCG(1, 2))
	a := r.Uint64()
	r2 := rand.New(rand.NewPCG(1, 2))
	if a != r2.Uint64() { panic("rand/v2") }
	fmt.Println("OK: stdlib/math_rand_v2")
}
