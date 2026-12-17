package main
import ("encoding/hex"; "fmt"; "strings")
func main() {
	d := hex.Dump([]byte("hello")); if !strings.Contains(d, "68 65 6c 6c 6f") { panic(d) }
	fmt.Println("OK: extra/hex_dump")
}
