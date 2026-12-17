package main
import ("bytes"; "compress/lzw"; "fmt"; "io")
func main() {
	in := bytes.Repeat([]byte("lzw-repeat-"), 100)
	var buf bytes.Buffer
	w := lzw.NewWriter(&buf, lzw.LSB, 8)
	_, _ = w.Write(in); _ = w.Close()
	out, err := io.ReadAll(lzw.NewReader(&buf, lzw.LSB, 8))
	if err != nil || !bytes.Equal(out, in) { panic("lzw") }
	fmt.Println("OK: stdlib/lzw_roundtrip")
}
