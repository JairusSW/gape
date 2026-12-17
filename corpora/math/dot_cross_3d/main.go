package main
import "fmt"
type V3 struct{ x, y, z float64 }
func main() {
	a, b := V3{1, 0, 0}, V3{0, 1, 0}
	c := V3{a.y*b.z - a.z*b.y, a.z*b.x - a.x*b.z, a.x*b.y - a.y*b.x}
	dot := a.x*b.x + a.y*b.y + a.z*b.z
	if dot != 0 || c != (V3{0, 0, 1}) { panic("v3") }
	fmt.Println("OK: math/dot_cross_3d")
}
