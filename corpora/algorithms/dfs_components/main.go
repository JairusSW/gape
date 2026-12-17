package main
import "fmt"
func main() {
	g := [][]int{{1}, {0, 2}, {1}, {4}, {3}, {}}
	vis := make([]bool, len(g))
	var dfs func(int)
	dfs = func(u int) {
		vis[u] = true
		for _, v := range g[u] { if !vis[v] { dfs(v) } }
	}
	comps := 0
	for i := range g { if !vis[i] { comps++; dfs(i) } }
	if comps != 3 { panic("dfs") }
	fmt.Println("OK: algorithms/dfs_components")
}
