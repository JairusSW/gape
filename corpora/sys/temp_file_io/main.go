package main
import ("fmt"; "os"; "path/filepath")
func main() {
	d, err := os.MkdirTemp("", "go-ape-c-*")
	if err != nil { panic(err) }
	defer os.RemoveAll(d)
	p := filepath.Join(d, "f.txt")
	if err := os.WriteFile(p, []byte("disk-ok"), 0644); err != nil { panic(err) }
	b, err := os.ReadFile(p)
	if err != nil || string(b) != "disk-ok" { panic("io") }
	fmt.Println("OK: sys/temp_file_io")
}
