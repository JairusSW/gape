package main
import "fmt"
var hugeBSS [8 << 20]byte
func main() {
	if hugeBSS[0] != 0 || hugeBSS[len(hugeBSS)-1] != 0 { panic("bss nonzero") }
	hugeBSS[12345] = 0xAB
	if hugeBSS[12345] != 0xAB { panic("bss write") }
	fmt.Println("OK: goape/large_bss")
}
