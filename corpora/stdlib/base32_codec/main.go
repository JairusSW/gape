package main
import ("encoding/base32"; "fmt")
func main() {
	enc := base32.StdEncoding.EncodeToString([]byte("portable"))
	dec, err := base32.StdEncoding.DecodeString(enc)
	if err != nil || string(dec) != "portable" { panic("b32") }
	fmt.Println("OK: stdlib/base32_codec")
}
