package main
import ("fmt"; "iter")
func evens(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i < n; i += 2 {
			if !yield(i) { return }
		}
	}
}
func main() {
	sum := 0
	for v := range evens(20) { sum += v }
	if sum != 90 { panic("iter") }
	fmt.Println("OK: basic/iter_rangefunc")
}
