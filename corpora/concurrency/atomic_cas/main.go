package main
import ("fmt"; "sync"; "sync/atomic")
func main() {
	var v atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				for {
					cur := v.Load()
					if v.CompareAndSwap(cur, cur+1) { break }
				}
			}
		}()
	}
	wg.Wait()
	if v.Load() != 1600 { panic("cas") }
	fmt.Println("OK: concurrency/atomic_cas")
}
