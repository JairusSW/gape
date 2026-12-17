package main
import ("fmt"; "sync")
func main() {
	jobs := make(chan int, 100)
	results := make(chan int, 100)
	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs { results <- j * j }
		}()
	}
	for i := 1; i <= 100; i++ { jobs <- i }
	close(jobs)
	wg.Wait()
	close(results)
	sum := 0
	for r := range results { sum += r }
	if sum != 338350 { panic("worker_pool") }
	fmt.Println("OK: concurrency/worker_pool")
}
