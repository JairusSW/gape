package main
import ("fmt"; "sync")
func merge(cs ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, c := range cs {
		wg.Add(1)
		go func(ch <-chan int) { defer wg.Done(); for v := range ch { out <- v } }(c)
	}
	go func() { wg.Wait(); close(out) }()
	return out
}
func main() {
	makeCh := func(base int) <-chan int {
		c := make(chan int)
		go func() { for i := 0; i < 10; i++ { c <- base + i }; close(c) }()
		return c
	}
	sum := 0
	for v := range merge(makeCh(0), makeCh(10), makeCh(20)) { sum += v }
	if sum != 30*29/2 { panic("fan_in") }
	fmt.Println("OK: concurrency/fan_in")
}
