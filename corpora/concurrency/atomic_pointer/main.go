package main
import ("fmt"; "sync/atomic")
type Config struct{ Port int }
func main() {
	var p atomic.Pointer[Config]
	p.Store(&Config{Port: 8080})
	if p.Load().Port != 8080 { panic("ptr") }
	fmt.Println("OK: concurrency/atomic_pointer")
}
