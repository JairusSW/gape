package main
import ("fmt"; "strings")
var bigStr = strings.Repeat("GOAPE-RODATA-BLOCK-", 4096)
func main() {
	if len(bigStr) != 19*4096 { panic("rodata") }
	fmt.Println("OK: goape/large_rodata")
}
