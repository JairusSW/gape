package main
import ("encoding/pem"; "fmt")
func main() {
	b := pem.EncodeToMemory(&pem.Block{Type: "TEST", Bytes: []byte("secret")})
	blk, _ := pem.Decode(b)
	if blk == nil || blk.Type != "TEST" || string(blk.Bytes) != "secret" { panic("pem") }
	fmt.Println("OK: stdlib/pem_codec")
}
