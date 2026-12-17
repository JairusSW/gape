package main
import "fmt"
type Stack[T any] struct{ items []T }
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }
func (s *Stack[T]) Pop() T {
	n := len(s.items) - 1
	v := s.items[n]
	s.items = s.items[:n]
	return v
}
func main() {
	var si Stack[int]
	for i := 1; i <= 10; i++ { si.Push(i) }
	sum := 0
	for i := 0; i < 10; i++ { sum += si.Pop() }
	if sum != 55 { panic("sum") }
	fmt.Println("OK: basic/generics_stack")
}
