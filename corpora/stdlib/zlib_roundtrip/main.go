package main
import ("bytes"; "compress/zlib"; "fmt"; "io")
func main() {
	in := bytes.Repeat([]byte("zlib-payload-123"), 150)
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	_, _ = zw.Write(in); _ = zw.Close()
	zr, err := zlib.NewReader(&buf)
	if err != nil { panic(err) }
	out, err := io.ReadAll(zr)
	if err != nil || !bytes.Equal(out, in) { panic("zlib") }
	fmt.Println("OK: stdlib/zlib_roundtrip")
}
