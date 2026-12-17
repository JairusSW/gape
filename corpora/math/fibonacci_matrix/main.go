package main
import "fmt"
func mul(a, b [2][2]uint64) [2][2]uint64 {
	return [2][2]uint64{
		{a[0][0]*b[0][0] + a[0][1]*b[1][0], a[0][0]*b[0][1] + a[0][1]*b[1][1]},
		{a[1][0]*b[0][0] + a[1][1]*b[1][0], a[1][0]*b[0][1] + a[1][1]*b[1][1]},
	}
}
func main() {
	res := [2][2]uint64{{1, 0}, {0, 1}}
	base := [2][2]uint64{{1, 1}, {1, 0}}
	for n := 50; n > 0; n >>= 1 {
		if n&1 != 0 { res = mul(res, base) }
		base = mul(base, base)
	}
	if res[0][1] != 12586269025 { panic("fib50") }
	fmt.Println("OK: math/fibonacci_matrix")
}
