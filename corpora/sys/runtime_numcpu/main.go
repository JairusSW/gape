package main
import ("fmt"; "runtime")
func main() {
	if runtime.NumCPU() < 1 || runtime.GOOS == "" || runtime.GOARCH == "" { panic("runtime") }
	fmt.Println("OK: sys/runtime_numcpu")
}
