package main
import "fmt"
func main() {
	ch := make(chan int, 16)
	for i := 1; i <= 16; i++ { ch <- i }
	close(ch)
	s := 0
	for v := range ch { s += v }
	if s != 136 { panic("chan") }
	fmt.Println("OK: concurrency/buffered_chan")
}
