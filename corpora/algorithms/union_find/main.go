package main
import "fmt"
type DSU struct{ p []int }
func (d *DSU) Find(x int) int {
	if d.p[x] != x { d.p[x] = d.Find(d.p[x]) }
	return d.p[x]
}
func (d *DSU) Union(a, b int) { d.p[d.Find(a)] = d.Find(b) }
func main() {
	d := &DSU{p: []int{0, 1, 2, 3, 4, 5}}
	d.Union(0, 1); d.Union(1, 2); d.Union(3, 4)
	if d.Find(0) != d.Find(2) || d.Find(0) == d.Find(3) { panic("dsu") }
	fmt.Println("OK: algorithms/union_find")
}
