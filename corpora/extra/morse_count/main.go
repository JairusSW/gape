package main
import ("fmt")
func main() {
	m := map[byte]string{'S': "...", 'O': "---"}; if m['S']+m['O']+m['S'] != "...---..." { panic("morse") }
	fmt.Println("OK: extra/morse_count")
}
