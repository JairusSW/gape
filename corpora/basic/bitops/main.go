package main
import ("fmt"; "math/bits")
func main() {
	x := uint64(0xF0F0000012345678)
	if bits.OnesCount64(x) != 21 { panic("popcnt") }
	if bits.RotateLeft64(bits.RotateLeft64(x, -13), 13) != x { panic("rot") }
	if bits.ReverseBytes64(bits.ReverseBytes64(x)) != x { panic("bswap") }
	fmt.Println("OK: basic/bitops")
}
