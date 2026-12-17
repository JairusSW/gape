package main
import "fmt"
func main() {
	a := []int{-2, 1, -3, 4, -1, 2, 1, -5, 4}
	best, cur := a[0], a[0]
	for _, v := range a[1:] {
		cur = max(v, cur+v)
		best = max(best, cur)
	}
	if best != 6 { panic("kadane") }
	fmt.Println("OK: algorithms/kadane_maxsub")
}
