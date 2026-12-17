package main
import ("archive/zip"; "bytes"; "fmt"; "io")
func main() {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("hi.txt")
	_, _ = w.Write([]byte("zip-ok")); _ = zw.Close()
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil || len(zr.File) != 1 { panic("zip") }
	rc, _ := zr.File[0].Open()
	got, _ := io.ReadAll(rc); _ = rc.Close()
	if string(got) != "zip-ok" { panic("zip body") }
	fmt.Println("OK: stdlib/zip_roundtrip")
}
