package main
import ("crypto/md5"; "encoding/hex"; "fmt")
func main() {
	s := md5.Sum([]byte("hello"))
	if hex.EncodeToString(s[:]) != "5d41402abc4b2a76b9719d911017c592" { panic("md5") }
	fmt.Println("OK: stdlib/crypto_md5")
}
