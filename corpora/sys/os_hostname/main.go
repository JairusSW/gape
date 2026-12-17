package main
import ("fmt"; "os")
func main() {
	h, err := os.Hostname()
	if err != nil || h == "" { panic("hostname") }
	fmt.Println("OK: sys/os_hostname")
}
