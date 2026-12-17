package main
import ("context"; "fmt")
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { <-ctx.Done(); done <- ctx.Err() }()
	cancel()
	if err := <-done; err != context.Canceled { panic(err) }
	fmt.Println("OK: concurrency/context_cancel")
}
