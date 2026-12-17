package main
import ("fmt"; "math/bits")
func main() {
	if bits.OnesCount64(0xFF00FF00^0x0F0F0F0F) != 16 { panic("hamming") }
	fmt.Println("OK: math/hamming_distance")
}
