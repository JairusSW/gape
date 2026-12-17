package main
import ("fmt"; "unicode/utf16")
func main() {
	in := []rune("Hello 🚀")
	if string(utf16.Decode(utf16.Encode(in))) != string(in) { panic("utf16") }
	fmt.Println("OK: stdlib/unicode_utf16")
}
