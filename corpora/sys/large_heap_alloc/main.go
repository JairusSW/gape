package main
import "fmt"
func main() {
	b := make([]byte, 8<<20)
	b[0] = 1; b[len(b)-1] = 2
	if b[0]+b[len(b)-1] != 3 { panic("heap") }
	fmt.Println("OK: sys/large_heap_alloc")
}
