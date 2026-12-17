package main
import ("crypto/hmac"; "crypto/sha256"; "fmt")
func main() {
	m1 := hmac.New(sha256.New, []byte("key")); m1.Write([]byte("msg"))
	m2 := hmac.New(sha256.New, []byte("key")); m2.Write([]byte("msg"))
	if !hmac.Equal(m1.Sum(nil), m2.Sum(nil)) { panic("hmac") }
	fmt.Println("OK: stdlib/crypto_hmac")
}
