package main
import ("fmt"; "sync"; "sync/atomic")
func main() {
	var wg sync.WaitGroup
	var total atomic.Int64
	for i := int64(1); i <= 100; i++ {
		wg.Add(1)
		go func(v int64) { defer wg.Done(); total.Add(v) }(i)
	}
	wg.Wait()
	if total.Load() != 5050 { panic("wg") }
	fmt.Println("OK: concurrency/goroutines_wg")
}
