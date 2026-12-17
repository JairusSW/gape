package main
import "fmt"
func main() {
	g := [][]int{{1}, {2}, {0, 3}, {4}, {3}}
	n := len(g)
	idx, low := make([]int, n), make([]int, n)
	on := make([]bool, n)
	var st []int
	timer, sccs := 0, 0
	var dfs func(int)
	dfs = func(u int) {
		timer++; idx[u], low[u] = timer, timer
		st = append(st, u); on[u] = true
		for _, v := range g[u] {
			if idx[v] == 0 { dfs(v); low[u] = min(low[u], low[v]) } else if on[v] { low[u] = min(low[u], idx[v]) }
		}
		if low[u] == idx[u] {
			sccs++
			for { w := st[len(st)-1]; st = st[:len(st)-1]; on[w] = false; if w == u { break } }
		}
	}
	for i := 0; i < n; i++ { if idx[i] == 0 { dfs(i) } }
	if sccs != 2 { panic("scc") }
	fmt.Println("OK: algorithms/tarjan_scc")
}
