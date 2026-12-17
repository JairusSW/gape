package main
import "fmt"
func main() {
	if min(5, 2, 9, -1, 4) != -1 || max("a", "z", "m") != "z" { panic("minmax") }
	fmt.Println("OK: basic/min_max_builtin")
}
