package main
import ("fmt"; "mime"; "strings")
func main() {
	mt, params, err := mime.ParseMediaType("text/html; charset=utf-8")
	if err != nil || mt != "text/html" || !strings.EqualFold(params["charset"], "utf-8") { panic("mime") }
	fmt.Println("OK: stdlib/mime_type")
}
