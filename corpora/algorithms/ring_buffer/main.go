package main
import "fmt"
type Ring struct{ buf []int; head, count int }
func (r *Ring) Push(v int) {
	if r.count == len(r.buf) { r.buf[r.head] = v; r.head = (r.head + 1) % len(r.buf); return }
	r.buf[(r.head+r.count)%len(r.buf)] = v; r.count++
}
func (r *Ring) Pop() int {
	v := r.buf[r.head]; r.head = (r.head + 1) % len(r.buf); r.count--; return v
}
func main() {
	r := &Ring{buf: make([]int, 4)}
	for i := 1; i <= 6; i++ { r.Push(i) }
	if r.Pop() != 3 || r.Pop() != 4 { panic("ring") }
	fmt.Println("OK: algorithms/ring_buffer")
}
