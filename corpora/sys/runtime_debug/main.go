package main
import ("fmt"; "runtime/debug")
func main() {
	st := debug.Stack()
	if len(st) == 0 { panic("stack") }
	fmt.Println("OK: sys/runtime_debug")
}
