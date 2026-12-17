package main
import ("fmt"; "runtime")
func main() {
	// Verify runtime.SetFinalizer doesn't crash under in-memory loader.
	x := new(int)
	*x = 7
	runtime.SetFinalizer(x, func(*int) {})
	runtime.KeepAlive(x)
	fmt.Println("OK: sys/finalizer_cleanup")
}
