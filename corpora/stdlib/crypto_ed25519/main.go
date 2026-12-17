package main
import ("crypto/ed25519"; "crypto/rand"; "fmt")
func main() {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil { panic(err) }
	msg := []byte("sign me")
	sig := ed25519.Sign(priv, msg)
	if !ed25519.Verify(pub, msg, sig) { panic("ed25519") }
	fmt.Println("OK: stdlib/crypto_ed25519")
}
