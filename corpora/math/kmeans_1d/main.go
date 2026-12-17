package main
import ("fmt"; "math")
func main() {
	pts := []float64{1, 2, 3, 10, 11, 12}
	c0, c1 := 0.0, 15.0
	for it := 0; it < 10; it++ {
		var s0, s1 float64; var n0, n1 int
		for _, p := range pts {
			if math.Abs(p-c0) <= math.Abs(p-c1) { s0 += p; n0++ } else { s1 += p; n1++ }
		}
		c0, c1 = s0/float64(n0), s1/float64(n1)
	}
	if math.Abs(c0-2) > 1e-9 || math.Abs(c1-11) > 1e-9 { panic("kmeans") }
	fmt.Println("OK: math/kmeans_1d")
}
