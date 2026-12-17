package main
import ("fmt"; "slices")
func msort(a []int) []int {
	if len(a) <= 1 { return a }
	m := len(a) / 2
	l, r := msort(a[:m]), msort(a[m:])
	out := make([]int, 0, len(a))
	i, j := 0, 0
	for i < len(l) && j < len(r) {
		if l[i] <= r[j] { out = append(out, l[i]); i++ } else { out = append(out, r[j]); j++ }
	}
	return append(append(out, l[i:]...), r[j:]...)
}
func main() {
	a := msort([]int{42, 17, 99, 3, 25, 11, 8, 64})
	if !slices.IsSorted(a) { panic("msort") }
	fmt.Println("OK: algorithms/mergesort")
}
