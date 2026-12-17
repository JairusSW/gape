package main
import "fmt"
type BIT []int
func (b BIT) Add(i, v int) { for ; i < len(b); i += i & -i { b[i] += v } }
func (b BIT) Sum(i int) int { s := 0; for ; i > 0; i -= i & -i { s += b[i] }; return s }
func main() {
	b := make(BIT, 11)
	for i := 1; i <= 10; i++ { b.Add(i, i) }
	if b.Sum(10) != 55 || b.Sum(5) != 15 { panic("bit") }
	fmt.Println("OK: algorithms/fenwick_tree")
}
