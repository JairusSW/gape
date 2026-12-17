package main
import ("fmt"; "sync"; "sync/atomic")
func main() {
	var n atomic.Int32
	fn := sync.OnceValue(func() int { n.Add(1); return 123 })
	if fn() != 123 || fn() != 123 || n.Load() != 1 { panic("OnceValue") }
	fmt.Println("OK: concurrency/once_func")
}
