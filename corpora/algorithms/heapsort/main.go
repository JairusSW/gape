package main
import ("container/heap"; "fmt"; "slices")
type IntHeap []int
func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *IntHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *IntHeap) Pop() any          { old := *h; x := old[len(old)-1]; *h = old[:len(old)-1]; return x }
func main() {
	h := &IntHeap{9, 1, 5, 3, 8, 2, 7}
	heap.Init(h)
	var out []int
	for h.Len() > 0 { out = append(out, heap.Pop(h).(int)) }
	if !slices.IsSorted(out) || len(out) != 7 { panic("heapsort") }
	fmt.Println("OK: algorithms/heapsort")
}
