package main
import "fmt"
type Edge struct{ to, w int }
func main() {
	g := [][]Edge{{{1, 4}, {2, 1}}, {{3, 1}}, {{1, 2}, {3, 5}}, {}}
	const inf = 1 << 30
	dist := []int{0, inf, inf, inf}
	used := make([]bool, 4)
	for i := 0; i < 4; i++ {
		u := -1
		for v := 0; v < 4; v++ { if !used[v] && (u == -1 || dist[v] < dist[u]) { u = v } }
		used[u] = true
		for _, e := range g[u] {
			if dist[u]+e.w < dist[e.to] { dist[e.to] = dist[u] + e.w }
		}
	}
	if dist[3] != 4 { panic("dijkstra") }
	fmt.Println("OK: algorithms/dijkstra")
}
