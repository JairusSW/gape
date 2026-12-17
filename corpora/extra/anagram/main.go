package main
import ("fmt"; "slices")
func main() {
	a, b := []byte("listen"), []byte("silent"); slices.Sort(a); slices.Sort(b); if string(a) != string(b) { panic("ana") }
	fmt.Println("OK: extra/anagram")
}
