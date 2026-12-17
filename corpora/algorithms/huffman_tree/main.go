package main
import ("container/heap"; "fmt")
type hnode struct{ freq int; ch byte; l, r *hnode }
type hheap []*hnode
func (h hheap) Len() int           { return len(h) }
func (h hheap) Less(i, j int) bool { return h[i].freq < h[j].freq }
func (h hheap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *hheap) Push(x any)        { *h = append(*h, x.(*hnode)) }
func (h *hheap) Pop() any          { o := *h; x := o[len(o)-1]; *h = o[:len(o)-1]; return x }
func main() {
	h := &hheap{{5, 'a', nil, nil}, {9, 'b', nil, nil}, {12, 'c', nil, nil}, {13, 'd', nil, nil}, {16, 'e', nil, nil}, {45, 'f', nil, nil}}
	heap.Init(h)
	for h.Len() > 1 {
		a, b := heap.Pop(h).(*hnode), heap.Pop(h).(*hnode)
		heap.Push(h, &hnode{freq: a.freq + b.freq, l: a, r: b})
	}
	if (*h)[0].freq != 100 { panic("huff") }
	fmt.Println("OK: algorithms/huffman_tree")
}
