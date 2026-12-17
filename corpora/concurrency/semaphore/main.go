package main
import ("fmt"; "sync"; "sync/atomic")
func main() {
	sem := make(chan struct{}, 4)
	var cur, peak atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			c := cur.Add(1)
			for {
				p := peak.Load()
				if c <= p || peak.CompareAndSwap(p, c) { break }
			}
			cur.Add(-1)
			<-sem
		}()
	}
	wg.Wait()
	if peak.Load() > 4 { panic("sem") }
	fmt.Println("OK: concurrency/semaphore")
}
