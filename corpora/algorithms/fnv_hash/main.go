package main
import ("fmt"; "hash/fnv")
func main() {
	h := fnv.New64a()
	h.Write([]byte("gape"))
	if h.Sum64() == 0 { panic("fnv") }
	fmt.Println("OK: algorithms/fnv_hash")
}
