package main
import ("crypto/ecdsa"; "crypto/elliptic"; "crypto/rand"; "crypto/sha256"; "fmt")
func main() {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil { panic(err) }
	h := sha256.Sum256([]byte("ecdsa test"))
	sig, err := ecdsa.SignASN1(rand.Reader, priv, h[:])
	if err != nil || !ecdsa.VerifyASN1(&priv.PublicKey, h[:], sig) { panic("ecdsa") }
	fmt.Println("OK: stdlib/crypto_ecdsa")
}
