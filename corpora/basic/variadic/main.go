package main
import "fmt"
func sum(nums ...int) int {
	t := 0
	for _, n := range nums { t += n }
	return t
}
func main() {
	if sum(1, 2, 3, 4, 5) != 15 || sum([]int{10, 20, 30}...) != 60 { panic("variadic") }
	fmt.Println("OK: basic/variadic")
}
