package main
import ("fmt"; "runtime"; "sync")
func main() {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			s := 0
			for j := 0; j < 1000; j++ { s += j }
			if s != 499500 { panic("tls") }
		}()
	}
	wg.Wait()
	fmt.Println("OK: goape/tls_many_threads")
}
