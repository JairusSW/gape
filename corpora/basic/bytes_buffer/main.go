package main
import ("bytes"; "fmt")
func main() {
	var b bytes.Buffer
	for i := 0; i < 100; i++ { b.WriteString("ab") }
	if b.Len() != 200 || !bytes.HasPrefix(b.Bytes(), []byte("abab")) { panic("buf") }
	fmt.Println("OK: basic/bytes_buffer")
}
