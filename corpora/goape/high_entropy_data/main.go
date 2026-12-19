package main
import ("crypto/sha256"; "fmt")
func main() {
	// Generate pseudo-random incompressible data in memory to stress Zstd literal/raw blocks.
	buf := make([]byte, 256*1024)
	x := uint64(0x123456789ABCDEF0)
	for i := range buf {
		x ^= x << 13; x ^= x >> 7; x ^= x << 17
		buf[i] = byte(x)
	}
	s := sha256.Sum256(buf)
	if s[0] == 0 && s[1] == 0 && s[2] == 0 { panic("entropy") }
	fmt.Println("OK: goape/high_entropy_data")
}
