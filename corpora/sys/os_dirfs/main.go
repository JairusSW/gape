package main
import ("fmt"; "io/fs"; "os"; "path/filepath")
func main() {
	d, _ := os.MkdirTemp("", "go-ape-dfs-*")
	defer os.RemoveAll(d)
	_ = os.WriteFile(filepath.Join(d, "x.txt"), []byte("dirfs"), 0644)
	b, err := fs.ReadFile(os.DirFS(d), "x.txt")
	if err != nil || string(b) != "dirfs" { panic("dirfs") }
	fmt.Println("OK: sys/os_dirfs")
}
