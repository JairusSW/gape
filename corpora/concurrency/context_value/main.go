package main
import ("context"; "fmt")
type key string
func main() {
	ctx := context.WithValue(context.Background(), key("user"), "go-ape")
	if ctx.Value(key("user")) != "go-ape" { panic("val") }
	fmt.Println("OK: concurrency/context_value")
}
