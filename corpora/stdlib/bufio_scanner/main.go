package main
import ("bufio"; "fmt"; "strings")
func main() {
	sc := bufio.NewScanner(strings.NewReader("one\ntwo\nthree\n"))
	var lines []string
	for sc.Scan() { lines = append(lines, sc.Text()) }
	if len(lines) != 3 || lines[1] != "two" { panic("scan") }
	fmt.Println("OK: stdlib/bufio_scanner")
}
