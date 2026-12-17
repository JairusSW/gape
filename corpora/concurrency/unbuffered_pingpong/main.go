package main
import "fmt"
func main() {
	ping, pong := make(chan int), make(chan int)
	go func() {
		for v := range ping { pong <- v + 1 }
		close(pong)
	}()
	cur := 0
	for i := 0; i < 50; i++ {
		ping <- cur
		cur = <-pong
	}
	close(ping)
	if cur != 50 { panic("pingpong") }
	fmt.Println("OK: concurrency/unbuffered_pingpong")
}
