package main
import ("fmt")
func main() {
	const alpha = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"; if len(alpha) != 58 { panic("b58") }
	fmt.Println("OK: extra/base58_alphabet")
}
