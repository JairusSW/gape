package main
import ("fmt"; "strings")
func main() {
	var name string
	var age int
	var score float64
	n, err := fmt.Fscanf(strings.NewReader("alice 30 98.5"), "%s %d %f", &name, &age, &score)
	if err != nil || n != 3 || name != "alice" || age != 30 || score != 98.5 { panic("scan") }
	fmt.Println("OK: basic/fmt_scan")
}
