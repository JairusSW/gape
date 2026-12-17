package main
import ("fmt"; "os")
func main() {
	orig, err := os.Getwd()
	if err != nil { panic(err) }
	if err := os.Chdir(os.TempDir()); err != nil { panic(err) }
	if err := os.Chdir(orig); err != nil { panic(err) }
	fmt.Println("OK: sys/os_chdir")
}
