package main
import ("fmt")
func main() {
	rot := func(s string) string { b := []byte(s); for i, c := range b { if c >= 'a' && c <= 'z' { b[i] = 'a' + (c-'a'+13)%26 } }; return string(b) }; if rot(rot("hello")) != "hello" { panic("rot13") }
	fmt.Println("OK: extra/rot13")
}
