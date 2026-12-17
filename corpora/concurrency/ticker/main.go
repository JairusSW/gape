package main
import ("fmt"; "time")
func main() {
	tk := time.NewTicker(2 * time.Millisecond)
	defer tk.Stop()
	count := 0
	for range tk.C {
		count++
		if count == 3 { break }
	}
	if count != 3 { panic("ticker") }
	fmt.Println("OK: concurrency/ticker")
}
