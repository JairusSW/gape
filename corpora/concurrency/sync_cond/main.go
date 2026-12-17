package main
import ("fmt"; "sync")
func main() {
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	ready := false
	done := make(chan struct{})
	go func() {
		mu.Lock()
		for !ready { cond.Wait() }
		mu.Unlock()
		close(done)
	}()
	mu.Lock(); ready = true; cond.Broadcast(); mu.Unlock()
	<-done
	fmt.Println("OK: concurrency/sync_cond")
}
