package main
import ("context"; "fmt")
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan bool, 1)
	stop := context.AfterFunc(ctx, func() { ch <- true })
	_ = stop
	cancel()
	if !<-ch { panic("afterfunc") }
	fmt.Println("OK: concurrency/afterfunc")
}
