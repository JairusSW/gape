package main
import ("bytes"; "fmt")
func main() {
	if len(bytes.Split([]byte("1,2,3,4"), []byte(","))) != 4 { panic("split") }
	fmt.Println("OK: extra/bytes_split")
}
