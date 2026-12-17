package main
import ("fmt"; "unicode/utf8")
func main() {
	s := "αcτµαlly pδrταblε 🚀"
	if !utf8.ValidString(s) { panic("invalid utf8") }
	if utf8.RuneCountInString(s) != 19 { panic("count") }
	r, sz := utf8.DecodeLastRuneInString(s)
	if r != '🚀' || sz != 4 { panic("rocket") }
	fmt.Println("OK: basic/utf8_runes")
}
