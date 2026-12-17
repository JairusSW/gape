package main
import ("fmt"; "unicode")
func main() {
	digits, letters, spaces := 0, 0, 0
	for _, r := range "Hello 123 世界!" {
		switch {
		case unicode.IsDigit(r): digits++
		case unicode.IsLetter(r): letters++
		case unicode.IsSpace(r): spaces++
		}
	}
	if digits != 3 || letters != 7 || spaces != 2 { panic("unicode") }
	fmt.Println("OK: basic/unicode_categories")
}
