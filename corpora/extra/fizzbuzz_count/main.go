package main
import ("fmt")
func main() {
	fb := 0; for i := 1; i <= 100; i++ { if i%15 == 0 { fb++ } }; if fb != 6 { panic("fb") }
	fmt.Println("OK: extra/fizzbuzz_count")
}
