package main
import ("fmt"; "os"; "path/filepath")
func main() {
	d, _ := os.MkdirTemp("", "go-ape-s-*")
	defer os.RemoveAll(d)
	p := filepath.Join(d, "f")
	_ = os.WriteFile(p, make([]byte, 4096), 0644)
	fi, err := os.Stat(p)
	if err != nil || fi.Size() != 4096 || fi.IsDir() { panic("stat") }
	fmt.Println("OK: sys/os_stat_size")
}
