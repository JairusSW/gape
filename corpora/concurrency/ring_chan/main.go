package main
import "fmt"
func main() {
	const N = 16
	chans := make([]chan int, N)
	for i := range chans { chans[i] = make(chan int, 1) }
	for i := 0; i < N-1; i++ {
		go func(in, out chan int) { out <- (<-in) + 1 }(chans[i], chans[i+1])
	}
	chans[0] <- 1
	if got := <-chans[N-1]; got != N { panic("ring") }
	fmt.Println("OK: concurrency/ring_chan")
}
