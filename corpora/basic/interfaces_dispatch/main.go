package main
import "fmt"
type Shape interface{ Area() int }
type Rect struct{ W, H int }
func (r Rect) Area() int { return r.W * r.H }
type Sq struct{ S int }
func (s Sq) Area() int { return s.S * s.S }
func main() {
	shapes := []Shape{Rect{3, 4}, Sq{5}, Rect{2, 7}}
	total := 0
	for _, s := range shapes { total += s.Area() }
	if total != 12+25+14 { panic("area") }
	fmt.Println("OK: basic/interfaces_dispatch")
}
