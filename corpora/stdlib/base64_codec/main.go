package main
import ("encoding/base64"; "fmt")
func main() {
	enc := base64.StdEncoding.EncodeToString([]byte("go-ape-portable"))
	dec, err := base64.StdEncoding.DecodeString(enc)
	if err != nil || string(dec) != "go-ape-portable" { panic("b64") }
	fmt.Println("OK: stdlib/base64_codec")
}
