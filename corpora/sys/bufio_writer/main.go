package main
import ("bufio"; "bytes"; "fmt")
func main() {
	var raw bytes.Buffer
	bw := bufio.NewWriterSize(&raw, 64)
	for i := 0; i < 100; i++ { _, _ = bw.WriteString("xy") }
	_ = bw.Flush()
	if raw.Len() != 200 { panic("bw") }
	fmt.Println("OK: sys/bufio_writer")
}
