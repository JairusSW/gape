package main
import ("fmt"; "os"; "path/filepath")
func main() {
	d, _ := os.MkdirTemp("", "go-ape-r-*")
	defer os.RemoveAll(d)
	a, b := filepath.Join(d, "a"), filepath.Join(d, "b")
	_ = os.WriteFile(a, []byte("v1"), 0644)
	if err := os.Rename(a, b); err != nil { panic(err) }
	got, err := os.ReadFile(b)
	if err != nil || string(got) != "v1" { panic("rename") }
	fmt.Println("OK: sys/os_rename_atomic")
}
