package main
import ("fmt"; "sort")
type Pt struct{ x, y int }
func cross(o, a, b Pt) int { return (a.x-o.x)*(b.y-o.y) - (a.y-o.y)*(b.x-o.x) }
func main() {
	pts := []Pt{{0, 0}, {1, 1}, {2, 2}, {0, 2}, {2, 0}, {1, 0}}
	sort.Slice(pts, func(i, j int) bool {
		if pts[i].x != pts[j].x { return pts[i].x < pts[j].x }
		return pts[i].y < pts[j].y
	})
	var lo, hi []Pt
	for _, p := range pts {
		for len(lo) >= 2 && cross(lo[len(lo)-2], lo[len(lo)-1], p) <= 0 { lo = lo[:len(lo)-1] }
		lo = append(lo, p)
	}
	for i := len(pts) - 1; i >= 0; i-- {
		p := pts[i]
		for len(hi) >= 2 && cross(hi[len(hi)-2], hi[len(hi)-1], p) <= 0 { hi = hi[:len(hi)-1] }
		hi = append(hi, p)
	}
	hull := append(lo[:len(lo)-1], hi[:len(hi)-1]...)
	if len(hull) != 4 { panic("hull") }
	fmt.Println("OK: algorithms/convex_hull")
}
