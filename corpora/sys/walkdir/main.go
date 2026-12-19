package main
import ("fmt"; "io/fs"; "os"; "path/filepath")
func main() {
	d, _ := os.MkdirTemp("", "go-ape-w-*")
	defer os.RemoveAll(d)
	_ = os.MkdirAll(filepath.Join(d, "a", "b"), 0755)
	_ = os.WriteFile(filepath.Join(d, "a", "1.txt"), []byte("1"), 0644)
	_ = os.WriteFile(filepath.Join(d, "a", "b", "2.txt"), []byte("2"), 0644)
	files := 0
	_ = filepath.WalkDir(d, func(_ string, de fs.DirEntry, err error) error {
		if err == nil && !de.IsDir() { files++ }
		return nil
	})
	if files != 2 { panic("walkdir") }
	fmt.Println("OK: sys/walkdir")
}
