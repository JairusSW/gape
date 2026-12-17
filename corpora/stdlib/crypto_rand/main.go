package main
import ("crypto/rand"; "fmt")
func main() {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil { panic(err) }
	allZero := true
	for _, v := range b { if v != 0 { allZero = false } }
	if allZero { panic("zero rand") }
	fmt.Println("OK: stdlib/crypto_rand")
}
