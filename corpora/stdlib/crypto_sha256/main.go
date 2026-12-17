package main
import ("crypto/sha256"; "encoding/hex"; "fmt")
func main() {
	s := sha256.Sum256([]byte("abc"))
	if hex.EncodeToString(s[:]) != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" { panic("sha256") }
	fmt.Println("OK: stdlib/crypto_sha256")
}
