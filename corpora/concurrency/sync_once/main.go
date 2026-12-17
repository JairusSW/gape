package main
import ("fmt"; "sync"; "sync/atomic")
func main() {
	var once sync.Once
	var calls atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); once.Do(func() { calls.Add(1) }) }()
	}
	wg.Wait()
	if calls.Load() != 1 { panic("once") }
	fmt.Println("OK: concurrency/sync_once")
}
