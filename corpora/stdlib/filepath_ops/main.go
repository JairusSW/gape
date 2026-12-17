package main
import ("fmt"; "path/filepath")
func main() {
	p := filepath.Join("a", "b", "..", "c.txt")
	if filepath.Base(p) != "c.txt" || filepath.Ext(p) != ".txt" { panic(p) }
	fmt.Println("OK: stdlib/filepath_ops")
}
