package main
import "fmt"
func main() {
	const N = 10000
	comp := make([]bool, N+1)
	cnt := 0
	for i := 2; i <= N; i++ {
		if !comp[i] {
			cnt++
			for j := i * i; j <= N; j += i { comp[j] = true }
		}
	}
	if cnt != 1229 { panic("sieve") }
	fmt.Println("OK: algorithms/prime_sieve")
}
