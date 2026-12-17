package main
import ("fmt"; "hash/adler32")
func main() {
	if adler32.Checksum([]byte("Wikipedia")) != 0x11e60398 { panic("adler32") }
	fmt.Println("OK: algorithms/adler32_hash")
}
