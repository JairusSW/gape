package main
import ("crypto/hmac"; "crypto/sha512"; "fmt")
func main() {
	h := hmac.New(sha512.New, []byte("k")); h.Write([]byte("v")); if len(h.Sum(nil)) != 64 { panic("h512") }
	fmt.Println("OK: extra/hmac_sha512")
}
