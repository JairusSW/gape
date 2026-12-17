package main
import ("fmt"; "runtime")
func main() {
	var m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m1)
	s := make([][]byte, 200)
	for i := range s { s[i] = make([]byte, 4096) }
	s = nil
	runtime.GC()
	runtime.ReadMemStats(&m2)
	if m2.NumGC <= m1.NumGC { panic("gc") }
	fmt.Println("OK: sys/runtime_gc")
}
