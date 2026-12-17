package main
import (_ "embed"; "fmt"; "strings")
//go:embed main.go
var selfSrc string
func main() {
	if !strings.Contains(selfSrc, "OK: sys/embed_file") { panic("embed") }
	fmt.Println("OK: sys/embed_file")
}
