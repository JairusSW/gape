package main
import ("fmt"; "math")
type Quat struct{ w, x, y, z float64 }
func mul(a, b Quat) Quat {
	return Quat{
		a.w*b.w - a.x*b.x - a.y*b.y - a.z*b.z,
		a.w*b.x + a.x*b.w + a.y*b.z - a.z*b.y,
		a.w*b.y - a.x*b.z + a.y*b.w + a.z*b.x,
		a.w*b.z + a.x*b.y - a.y*b.x + a.z*b.w,
	}
}
func main() {
	// 90 deg rotation around Z maps (1,0,0) -> (0,1,0)
	s := math.Sin(math.Pi / 4); c := math.Cos(math.Pi / 4)
	q := Quat{c, 0, 0, s}; qi := Quat{c, 0, 0, -s}
	r := mul(mul(q, Quat{0, 1, 0, 0}), qi)
	if math.Abs(r.x) > 1e-9 || math.Abs(r.y-1) > 1e-9 { panic("quat") }
	fmt.Println("OK: math/quaternion_rot")
}
