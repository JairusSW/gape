package main
import ("fmt"; "math")
func main() {
	// Dominant eigenvalue of [[2,1],[1,2]] is 3
	vx, vy := 1.0, 0.5
	var lam float64
	for i := 0; i < 40; i++ {
		nx, ny := 2*vx+vy, vx+2*vy
		norm := math.Hypot(nx, ny)
		lam = (vx*nx + vy*ny) / (vx*vx + vy*vy)
		vx, vy = nx/norm, ny/norm
	}
	if math.Abs(lam-3.0) > 1e-9 { panic("eigen") }
	fmt.Println("OK: math/power_eigen")
}
