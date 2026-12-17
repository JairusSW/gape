package main
import ("fmt"; "regexp")
func main() {
	re := regexp.MustCompile(`^([a-z]+)/([a-z0-9]+)$`)
	m := re.FindStringSubmatch("linux/arm64")
	if len(m) != 3 || m[1] != "linux" || m[2] != "arm64" { panic("regexp") }
	fmt.Println("OK: stdlib/regexp_match")
}
