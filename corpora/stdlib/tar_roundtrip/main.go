package main
import ("archive/tar"; "bytes"; "fmt"; "io")
func main() {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	body := []byte("hello tar")
	_ = tw.WriteHeader(&tar.Header{Name: "a.txt", Mode: 0644, Size: int64(len(body))})
	_, _ = tw.Write(body); _ = tw.Close()
	tr := tar.NewReader(&buf)
	hdr, err := tr.Next()
	if err != nil || hdr.Name != "a.txt" { panic("tar hdr") }
	got, _ := io.ReadAll(tr)
	if string(got) != "hello tar" { panic("tar body") }
	fmt.Println("OK: stdlib/tar_roundtrip")
}
