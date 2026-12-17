package main
import ("fmt"; "strconv")
func main() {
	if n, err := strconv.Atoi("-12345"); err != nil || n != -12345 { panic("atoi") }
	if f, err := strconv.ParseFloat("3.14159", 64); err != nil || f < 3.14 || f > 3.15 { panic("float") }
	if strconv.FormatInt(255, 16) != "ff" { panic("hex") }
	if b, err := strconv.ParseBool("true"); err != nil || !b { panic("bool") }
	fmt.Println("OK: basic/strconv_all")
}
