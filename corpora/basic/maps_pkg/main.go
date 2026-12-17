package main
import ("fmt"; "maps")
func main() {
	m1 := map[string]int{"a": 1, "b": 2, "c": 3}
	m2 := maps.Clone(m1)
	maps.DeleteFunc(m2, func(k string, v int) bool { return v%2 == 0 })
	if len(m2) != 2 || m2["a"] != 1 || m2["c"] != 3 { panic("maps") }
	fmt.Println("OK: basic/maps_pkg")
}
