package main
import ("fmt"; "path")
func main() {
	if path.Clean("/a/b/../c/./d") != "/a/c/d" { panic("path") }
	fmt.Println("OK: extra/path_clean")
}
