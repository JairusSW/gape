package main
import ("fmt"; "runtime")
func main() {
	prev := runtime.GOMAXPROCS(2)
	runtime.GOMAXPROCS(prev)
	if prev < 1 { panic("procs") }
	fmt.Println("OK: sys/gomaxprocs")
}
