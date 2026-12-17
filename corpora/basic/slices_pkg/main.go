package main
import ("fmt"; "slices")
func main() {
	a := []int{5, 2, 9, 1, 5, 6}
	slices.Sort(a)
	a = slices.Compact(a)
	if !slices.Equal(a, []int{1, 2, 5, 6, 9}) { panic("compact") }
	if idx, ok := slices.BinarySearch(a, 6); !ok || idx != 3 { panic("bsearch") }
	fmt.Println("OK: basic/slices_pkg")
}
