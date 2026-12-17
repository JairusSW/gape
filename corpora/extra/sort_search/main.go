package main
import ("fmt"; "sort")
func main() {
	a := []int{10, 20, 30, 40}; if sort.SearchInts(a, 25) != 2 { panic("sints") }
	fmt.Println("OK: extra/sort_search")
}
