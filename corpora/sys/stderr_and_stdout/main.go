package main
import ("fmt"; "os")
func main() {
	fmt.Fprint(os.Stderr, "")
	fmt.Println("OK: sys/stderr_and_stdout")
}
