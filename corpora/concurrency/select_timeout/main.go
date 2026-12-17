package main
import ("fmt"; "time")
func main() {
	ch := make(chan int)
	select {
	case <-ch: panic("unexpected")
	case <-time.After(5 * time.Millisecond):
	}
	fmt.Println("OK: concurrency/select_timeout")
}
