package main
import ("bytes"; "fmt"; "html/template")
func main() {
	t := template.Must(template.New("h").Parse("<p>{{.}}</p>"))
	var buf bytes.Buffer
	_ = t.Execute(&buf, "<script>x</script>")
	if buf.String() != "<p>&lt;script&gt;x&lt;/script&gt;</p>" { panic(buf.String()) }
	fmt.Println("OK: stdlib/html_template")
}
