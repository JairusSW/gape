package main
import "fmt"
func run() (out []int) {
	for i := 1; i <= 5; i++ {
		i := i
		defer func() { out = append(out, i) }()
	}
	return
}
func main() {
	got := run()
	for i, want := range []int{5, 4, 3, 2, 1} {
		if got[i] != want { panic("defer order") }
	}
	fmt.Println("OK: basic/defer_order")
}
