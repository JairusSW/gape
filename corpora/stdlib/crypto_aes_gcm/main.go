package main
import ("bytes"; "crypto/aes"; "crypto/cipher"; "fmt")
func main() {
	key := make([]byte, 32)
	blk, err := aes.NewCipher(key)
	if err != nil { panic(err) }
	gcm, err := cipher.NewGCM(blk)
	if err != nil { panic(err) }
	nonce := make([]byte, gcm.NonceSize())
	pt := []byte("actually portable executable")
	ct := gcm.Seal(nil, nonce, pt, nil)
	out, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil || !bytes.Equal(out, pt) { panic("gcm") }
	fmt.Println("OK: stdlib/crypto_aes_gcm")
}
