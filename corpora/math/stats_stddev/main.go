package main
import ("fmt"; "math")
func main() {
	a := []float64{2, 4, 4, 4, 5, 5, 7, 9}
	mean := 0.0
	for _, v := range a { mean += v }
	mean /= float64(len(a))
	var vsum float64
	for _, v := range a { d := v - mean; vsum += d * d }
	if math.Abs(math.Sqrt(vsum/float64(len(a)))-2.0) > 1e-12 { panic("stddev") }
	fmt.Println("OK: math/stats_stddev")
}
