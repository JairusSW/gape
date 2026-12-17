package main
import "fmt"
func main() {
	c := make([]int, 11)
	c[0] = 1
	for n := 1; n <= 10; n++ {
		for i := 0; i < n; i++ { c[n] += c[i] * c[n-1-i] }
	}
	if c[10] != 16796 { panic("catalan") }
	fmt.Println("OK: math/catalan_numbers")
}
