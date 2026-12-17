package main
import ("bytes"; "fmt"; "sync")
func main() {
	pool := sync.Pool{New: func() any { return new(bytes.Buffer) }}
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b := pool.Get().(*bytes.Buffer)
			b.Reset()
			b.WriteString("hello")
			if b.String() != "hello" { panic("pool") }
			pool.Put(b)
		}()
	}
	wg.Wait()
	fmt.Println("OK: concurrency/sync_pool")
}
