package main
import ("fmt")
func main() {
	n := 4; g := make([][]int, n); for i := range g { g[i] = make([]int, n) }; t, b, l, r, v := 0, n-1, 0, n-1, 1; for t <= b && l <= r { for i := l; i <= r; i++ { g[t][i] = v; v++ }; t++; for i := t; i <= b; i++ { g[i][r] = v; v++ }; r--; for i := r; i >= l; i-- { g[b][i] = v; v++ }; b--; for i := b; i >= t; i-- { g[i][l] = v; v++ }; l++ }; if v != 17 { panic("spiral") }
	fmt.Println("OK: extra/spiral_matrix")
}
