package main
import "fmt"
func solve(n int) int {
	cnt := 0
	var dfs func(r, cols, d1, d2 int)
	dfs = func(r, cols, d1, d2 int) {
		if r == n { cnt++; return }
		avail := ((1 << n) - 1) &^ (cols | d1 | d2)
		for avail != 0 {
			bit := avail & -avail
			avail &^= bit
			dfs(r+1, cols|bit, (d1|bit)<<1, (d2|bit)>>1)
		}
	}
	dfs(0, 0, 0, 0)
	return cnt
}
func main() {
	if solve(8) != 92 { panic("nqueens") }
	fmt.Println("OK: algorithms/nqueens")
}
