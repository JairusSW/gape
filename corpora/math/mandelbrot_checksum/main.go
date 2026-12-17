package main
import "fmt"
func main() {
	total := 0
	for py := 0; py < 32; py++ {
		cy := -1.5 + 3.0*float64(py)/32.0
		for px := 0; px < 32; px++ {
			cx := -2.0 + 3.0*float64(px)/32.0
			var x, y float64
			it := 0
			for x*x+y*y <= 4.0 && it < 50 {
				x, y = x*x-y*y+cx, 2*x*y+cy
				it++
			}
			total += it
		}
	}
	if total <= 0 { panic("mandelbrot") }
	fmt.Println("OK: math/mandelbrot_checksum")
}
