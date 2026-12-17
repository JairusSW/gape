package main
import ("fmt"; "regexp")
func main() {
	re := regexp.MustCompile(`[0-9]+`); if re.ReplaceAllString("a1b22c", "#") != "a#b#c" { panic("rrep") }
	fmt.Println("OK: extra/regexp_replace")
}
