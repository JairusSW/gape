package main
import ("fmt"; "sync"; "sync/atomic")
func main() {
	var wg sync.WaitGroup
	var n atomic.Int32
	for i := 0; i < 500; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); n.Add(1) }()
	}
	wg.Wait()
	if n.Load() != 500 { panic("500g") }
	fmt.Println("OK: sys/many_goroutines")
}
