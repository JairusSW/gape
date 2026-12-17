package main
import ("bytes"; "compress/flate"; "fmt"; "io")
func main() {
	in := bytes.Repeat([]byte("flate-data"), 300)
	var buf bytes.Buffer
	fw, _ := flate.NewWriter(&buf, flate.BestCompression)
	_, _ = fw.Write(in); _ = fw.Close()
	out, err := io.ReadAll(flate.NewReader(&buf))
	if err != nil || !bytes.Equal(out, in) { panic("flate") }
	fmt.Println("OK: stdlib/flate_roundtrip")
}
