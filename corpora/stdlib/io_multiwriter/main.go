package main
import ("bytes"; "fmt"; "io")
func main() {
	var a, b bytes.Buffer
	w := io.MultiWriter(&a, &b)
	_, _ = w.Write([]byte("dual"))
	if a.String() != "dual" || b.String() != "dual" { panic("mw") }
	fmt.Println("OK: stdlib/io_multiwriter")
}
