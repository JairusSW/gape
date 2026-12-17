package main
import ("fmt"; "testing/fstest")
func main() {
	m := fstest.MapFS{"hello.txt": {Data: []byte("world")}}
	if err := fstest.TestFS(m, "hello.txt"); err != nil { panic(err) }
	fmt.Println("OK: stdlib/testing_fstest")
}
