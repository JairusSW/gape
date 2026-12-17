package main
import ("fmt"; "hash/crc32")
func main() {
	if crc32.ChecksumIEEE([]byte("123456789")) != 0xcbf43926 { panic("crc32") }
	fmt.Println("OK: algorithms/crc32_hash")
}
