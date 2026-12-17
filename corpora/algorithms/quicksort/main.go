package main
import ("fmt"; "slices")
func qsort(a []int) {
	if len(a) < 2 { return }
	p := a[len(a)/2]
	l, r := 0, len(a)-1
	for l <= r {
		for a[l] < p { l++ }
		for a[r] > p { r-- }
		if l <= r { a[l], a[r] = a[r], a[l]; l++; r-- }
	}
	if r > 0 { qsort(a[:r+1]) }
	if l < len(a) { qsort(a[l:]) }
}
func main() {
	a := []int{9, 3, 7, 1, 8, 2, 6, 4, 5, 0}
	qsort(a)
	if !slices.IsSorted(a) { panic("qsort") }
	fmt.Println("OK: algorithms/quicksort")
}
