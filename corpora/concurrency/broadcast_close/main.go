package main
import ("fmt"; "sync"; "sync/atomic")
func main() {
	start := make(chan struct{})
	var woke atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; woke.Add(1) }()
	}
	close(start)
	wg.Wait()
	if woke.Load() != 32 { panic("broadcast") }
	fmt.Println("OK: concurrency/broadcast_close")
}
