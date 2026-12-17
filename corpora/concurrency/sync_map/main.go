package main
import ("fmt"; "sync")
func main() {
	var sm sync.Map
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(k int) { defer wg.Done(); sm.Store(k, k*3) }(i)
	}
	wg.Wait()
	sum := 0
	sm.Range(func(_, v any) bool { sum += v.(int); return true })
	if sum != 64*63/2*3 { panic("sync.Map") }
	fmt.Println("OK: concurrency/sync_map")
}
