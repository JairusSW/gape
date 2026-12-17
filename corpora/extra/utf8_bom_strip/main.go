package main
import ("bytes"; "fmt")
func main() {
	b := []byte{0xEF, 0xBB, 0xBF, 'o', 'k'}; if string(bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})) != "ok" { panic("bom") }
	fmt.Println("OK: extra/utf8_bom_strip")
}
