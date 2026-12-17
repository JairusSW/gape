package main
import "fmt"
func main() {
	row := []int{1}
	for r := 1; r <= 10; r++ {
		next := make([]int, r+1)
		next[0], next[r] = 1, 1
		for i := 1; i < r; i++ { next[i] = row[i-1] + row[i] }
		row = next
	}
	if row[5] != 252 { panic("pascal") }
	fmt.Println("OK: math/pascal_triangle")
}
