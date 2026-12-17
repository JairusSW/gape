package main
import ("fmt"; "strings")
func main() {
	if len(strings.Fields("  a \t b \n c  ")) != 3 { panic("fields") }
	fmt.Println("OK: extra/strings_fields")
}
