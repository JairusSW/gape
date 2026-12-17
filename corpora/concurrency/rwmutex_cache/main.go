package main
import ("fmt"; "sync")
func main() {
	var mu sync.RWMutex
	m := map[int]int{}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(k int) {
			defer wg.Done()
			mu.Lock(); m[k] = k * k; mu.Unlock()
			mu.RLock(); v := m[k]; mu.RUnlock()
			if v != k*k { panic("rwmutex") }
		}(i)
	}
	wg.Wait()
	fmt.Println("OK: concurrency/rwmutex_cache")
}
