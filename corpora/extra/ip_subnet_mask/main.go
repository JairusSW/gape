package main
import ("fmt")
func main() {
	mask := uint32(0xFFFFFF00); if (0x0A000105 & mask) != 0x0A000100 { panic("mask") }
	fmt.Println("OK: extra/ip_subnet_mask")
}
