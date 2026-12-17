package main
import ("context"; "fmt")
type key string
func main() {
	ctx := context.WithValue(context.Background(), key("user"), "gape")
	if ctx.Value(key("user")) != "gape" { panic("val") }
	fmt.Println("OK: concurrency/context_value")
}
