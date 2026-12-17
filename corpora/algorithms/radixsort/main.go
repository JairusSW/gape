package main
import ("fmt"; "slices")
func radixSort(a []uint32) {
	buf := make([]uint32, len(a))
	for shift := uint(0); shift < 32; shift += 8 {
		var cnt [256]int
		for _, v := range a { cnt[(v>>shift)&0xFF]++ }
		sum := 0
		for i := range cnt { c := cnt[i]; cnt[i] = sum; sum += c }
		for _, v := range a { b := (v >> shift) & 0xFF; buf[cnt[b]] = v; cnt[b]++ }
		copy(a, buf)
	}
}
func main() {
	a := []uint32{100000, 5, 999999, 12, 0, 42, 65536}
	radixSort(a)
	if !slices.IsSorted(a) { panic("radix") }
	fmt.Println("OK: algorithms/radixsort")
}
