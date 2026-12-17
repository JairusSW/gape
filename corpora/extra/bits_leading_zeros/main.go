package main
import ("fmt"; "math/bits")
func main() {
	if bits.LeadingZeros32(1) != 31 || bits.TrailingZeros32(8) != 3 { panic("lz") }
	fmt.Println("OK: extra/bits_leading_zeros")
}
