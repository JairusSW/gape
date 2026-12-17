package main
import "fmt"
type SegTree struct{ n int; t []int }
func NewSeg(a []int) *SegTree {
	n := len(a)
	t := make([]int, 2*n)
	copy(t[n:], a)
	for i := n - 1; i > 0; i-- { t[i] = t[2*i] + t[2*i+1] }
	return &SegTree{n, t}
}
func (s *SegTree) Query(l, r int) int {
	res := 0
	for l, r = l+s.n, r+s.n; l < r; l, r = l/2, r/2 {
		if l&1 != 0 { res += s.t[l]; l++ }
		if r&1 != 0 { r--; res += s.t[r] }
	}
	return res
}
func main() {
	st := NewSeg([]int{1, 2, 3, 4, 5, 6, 7, 8})
	if st.Query(2, 6) != 18 { panic("segtree") }
	fmt.Println("OK: algorithms/segment_tree")
}
