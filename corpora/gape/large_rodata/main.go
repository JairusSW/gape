package main
import ("fmt"; "strings")
var bigStr = strings.Repeat("GAPE-RODATA-BLOCK-", 4096)
func main() {
	if len(bigStr) != 18*4096 { panic("rodata") }
	fmt.Println("OK: gape/large_rodata")
}
