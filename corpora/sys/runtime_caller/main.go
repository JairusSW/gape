package main
import ("fmt"; "runtime"; "strings")
func main() {
	pc, _, line, ok := runtime.Caller(0)
	if !ok || line <= 0 || !strings.Contains(runtime.FuncForPC(pc).Name(), "main.main") { panic("caller") }
	fmt.Println("OK: sys/runtime_caller")
}
