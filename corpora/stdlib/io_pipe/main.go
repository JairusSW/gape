package main
import ("fmt"; "io")
func main() {
	pr, pw := io.Pipe()
	go func() { _, _ = pw.Write([]byte("piped")); _ = pw.Close() }()
	b, err := io.ReadAll(pr)
	if err != nil || string(b) != "piped" { panic("io.Pipe") }
	fmt.Println("OK: stdlib/io_pipe")
}
