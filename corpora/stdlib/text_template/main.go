package main
import ("bytes"; "fmt"; "text/template")
func main() {
	t := template.Must(template.New("t").Parse("Hello {{.Name}} ({{len .Items}})"))
	var buf bytes.Buffer
	if err := t.Execute(&buf, struct{ Name string; Items []int }{"go-ape", []int{1, 2, 3}}); err != nil { panic(err) }
	if buf.String() != "Hello go-ape (3)" { panic(buf.String()) }
	fmt.Println("OK: stdlib/text_template")
}
