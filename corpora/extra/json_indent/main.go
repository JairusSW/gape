package main
import ("bytes"; "encoding/json"; "fmt")
func main() {
	var b bytes.Buffer; if err := json.Indent(&b, []byte(`{"a":1}`), "", "  "); err != nil || b.Len() < 8 { panic("indent") }
	fmt.Println("OK: extra/json_indent")
}
