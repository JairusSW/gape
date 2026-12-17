package main
import ("context"; "fmt"; "time")
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	<-ctx.Done()
	if ctx.Err() != context.DeadlineExceeded { panic(ctx.Err()) }
	fmt.Println("OK: concurrency/context_deadline")
}
