package main
import ("crypto/sha512"; "fmt")
func main() {
	s := sha512.Sum512([]byte("go-ape"))
	if len(s) != 64 || s[0] == 0 && s[1] == 0 { panic("sha512") }
	fmt.Println("OK: stdlib/crypto_sha512")
}
