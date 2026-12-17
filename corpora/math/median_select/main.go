package main
import ("fmt"; "slices")
func main() {
	a := []int{7, 1, 9, 3, 5, 11, 2}
	slices.Sort(a)
	if a[len(a)/2] != 5 { panic("median") }
	fmt.Println("OK: math/median_select")
}
