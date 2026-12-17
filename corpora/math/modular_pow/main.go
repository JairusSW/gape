package main
import "fmt"
func modPow(base, exp, mod uint64) uint64 {
	res := uint64(1)
	for exp > 0 {
		if exp&1 != 0 { res = (res * base) % mod }
		base = (base * base) % mod
		exp >>= 1
	}
	return res
}
func main() {
	if modPow(2, 100, 1000000007) != 976371285 { panic("modpow") }
	fmt.Println("OK: math/modular_pow")
}
