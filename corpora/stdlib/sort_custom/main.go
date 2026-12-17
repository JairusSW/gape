package main
import ("fmt"; "sort")
func main() {
	a := []string{"pear", "fig", "apple", "kiwi"}
	sort.SliceStable(a, func(i, j int) bool { return len(a[i]) < len(a[j]) })
	if a[0] != "fig" || a[3] != "apple" { panic("sort") }
	fmt.Println("OK: stdlib/sort_custom")
}
