package main
import "fmt"
func main() {
	g := [][]int{{1, 2}, {3}, {3}, {}}
	indeg := make([]int, 4)
	for _, nbrs := range g { for _, v := range nbrs { indeg[v]++ } }
	var q, order []int
	for i, d := range indeg { if d == 0 { q = append(q, i) } }
	for len(q) > 0 {
		u := q[0]; q = q[1:]
		order = append(order, u)
		for _, v := range g[u] { indeg[v]--; if indeg[v] == 0 { q = append(q, v) } }
	}
	if len(order) != 4 || order[0] != 0 || order[3] != 3 { panic("topo") }
	fmt.Println("OK: algorithms/toposort")
}
