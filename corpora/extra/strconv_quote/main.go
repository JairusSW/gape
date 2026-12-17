package main
import ("fmt"; "strconv")
func main() {
	q := strconv.Quote("a\nb"); u, err := strconv.Unquote(q); if err != nil || u != "a\nb" { panic("quote") }
	fmt.Println("OK: extra/strconv_quote")
}
