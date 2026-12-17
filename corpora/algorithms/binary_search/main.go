package main
import "fmt"
func bsearch(a []int, target int) int {
	lo, hi := 0, len(a)-1
	for lo <= hi {
		m := lo + (hi-lo)/2
		if a[m] == target { return m }
		if a[m] < target { lo = m + 1 } else { hi = m - 1 }
	}
	return -1
}
func main() {
	a := []int{2, 4, 6, 8, 10, 12, 14}
	if bsearch(a, 10) != 4 || bsearch(a, 7) != -1 { panic("bsearch") }
	fmt.Println("OK: algorithms/binary_search")
}
