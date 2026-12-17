package main
import ("fmt")
func main() {
	zz := func(x int64) uint64 { return uint64((x << 1) ^ (x >> 63)) }; unzz := func(u uint64) int64 { return int64((u >> 1) ^ -(u & 1)) }; for _, x := range []int64{0, -1, 1, -2, 123456, -987654} { if unzz(zz(x)) != x { panic("zz") } }
	fmt.Println("OK: extra/zigzag_codec")
}
