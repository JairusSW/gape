package main
import ("fmt")
func main() {
	for i := uint(0); i < 64; i++ { g := i ^ (i >> 1); x := g; for s := uint(1); s < 32; s <<= 1 { x ^= x >> s }; if x != i { panic("gray") } }
	fmt.Println("OK: extra/gray_code")
}
