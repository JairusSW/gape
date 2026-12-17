package main
import "fmt"
func main() {
	g := [][]int{{1, 2}, {3}, {3, 4}, {5}, {5}, {}}
	dist := []int{0, -1, -1, -1, -1, -1}
	q := []int{0}
	for len(q) > 0 {
		u := q[0]; q = q[1:]
		for _, v := range g[u] {
			if dist[v] == -1 { dist[v] = dist[u] + 1; q = append(q, v) }
		}
	}
	if dist[5] != 3 { panic("bfs") }
	fmt.Println("OK: algorithms/bfs_shortest")
}
