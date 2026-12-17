package main
import ("fmt"; "io"; "os")
func main() {
	r, w, err := os.Pipe()
	if err != nil { panic(err) }
	go func() { _, _ = w.WriteString("ospipe"); _ = w.Close() }()
	b, err := io.ReadAll(r)
	_ = r.Close()
	if err != nil || string(b) != "ospipe" { panic("os.Pipe") }
	fmt.Println("OK: sys/os_pipe")
}
