package main
import ("fmt"; "sync")
func main() {
	var mu sync.Mutex
	var wg sync.WaitGroup
	n := 0
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ { mu.Lock(); n++; mu.Unlock() }
		}()
	}
	wg.Wait()
	if n != 6400 { panic("mutex") }
	fmt.Println("OK: concurrency/mutex_counter")
}
