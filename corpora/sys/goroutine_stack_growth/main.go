package main
import "fmt"
func recurse(n int) int {
	var buf [256]byte
	buf[0] = byte(n)
	if n == 0 { return int(buf[0]) }
	return 1 + recurse(n-1)
}
func main() {
	if recurse(400) != 400 { panic("stack") }
	fmt.Println("OK: sys/goroutine_stack_growth")
}
