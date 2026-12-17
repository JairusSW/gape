package main
import ("encoding/hex"; "fmt")
func main() {
	s := hex.EncodeToString([]byte{0xDE, 0xAD, 0xBE, 0xEF})
	if s != "deadbeef" { panic(s) }
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 4 || b[0] != 0xDE { panic("hex") }
	fmt.Println("OK: stdlib/hex_codec")
}
