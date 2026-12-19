package main
import ("fmt"; "io"; "os"; "path/filepath")
func main() {
	d, _ := os.MkdirTemp("", "go-ape-sk-*")
	defer os.RemoveAll(d)
	p := filepath.Join(d, "f")
	_ = os.WriteFile(p, []byte("0123456789"), 0644)
	f, _ := os.Open(p); defer f.Close()
	_, _ = f.Seek(4, io.SeekStart)
	var b [3]byte
	_, _ = io.ReadFull(f, b[:])
	if string(b[:]) != "456" { panic("seek") }
	fmt.Println("OK: sys/seek_file")
}
