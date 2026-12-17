package main
import ("fmt"; "strings")
func main() {
	var sb strings.Builder
	sb.Grow(1024)
	for i := 0; i < 64; i++ { sb.WriteString("0123456789abcdef") }
	if sb.Len() != 1024 { panic("len") }
	fmt.Println("OK: basic/strings_builder")
}
