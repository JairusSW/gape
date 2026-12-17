package main
import ("fmt"; "os")
func main() {
	if len(os.Args) < 1 || os.Args[0] == "" { panic("empty argv0") }
	fmt.Println("OK: basic/args_echo")
}
