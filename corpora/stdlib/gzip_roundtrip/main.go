package main
import ("bytes"; "compress/gzip"; "fmt"; "io")
func main() {
	in := bytes.Repeat([]byte("go-ape-gzip-test!"), 200)
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	_, _ = gw.Write(in); _ = gw.Close()
	gr, err := gzip.NewReader(&buf)
	if err != nil { panic(err) }
	out, err := io.ReadAll(gr)
	if err != nil || !bytes.Equal(out, in) { panic("gzip") }
	fmt.Println("OK: stdlib/gzip_roundtrip")
}
