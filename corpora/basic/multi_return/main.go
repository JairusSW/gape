package main
import "fmt"
func divmod(a, b int) (q, r int) { return a / b, a % b }
func main() {
	q, r := divmod(100, 7)
	if q != 14 || r != 2 { panic("divmod") }
	fmt.Println("OK: basic/multi_return")
}
