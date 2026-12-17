package main
import "fmt"
func main() {
	s := []int{1, 2, 3, 4}
	clear(s)
	for _, v := range s { if v != 0 { panic("slice clear") } }
	m := map[string]int{"a": 1, "b": 2}
	clear(m)
	if len(m) != 0 { panic("map clear") }
	fmt.Println("OK: basic/clear_builtin")
}
