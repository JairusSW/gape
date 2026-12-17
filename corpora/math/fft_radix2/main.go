package main
import ("fmt"; "math"; "math/cmplx")
func fft(a []complex128) {
	n := len(a)
	if n <= 1 { return }
	even, odd := make([]complex128, n/2), make([]complex128, n/2)
	for i := 0; i < n/2; i++ { even[i], odd[i] = a[2*i], a[2*i+1] }
	fft(even); fft(odd)
	for k := 0; k < n/2; k++ {
		w := cmplx.Exp(complex(0, -2*math.Pi*float64(k)/float64(n))) * odd[k]
		a[k], a[k+n/2] = even[k]+w, even[k]-w
	}
}
func main() {
	a := []complex128{1, 1, 1, 1, 0, 0, 0, 0}
	fft(a)
	if math.Abs(real(a[0])-4.0) > 1e-9 { panic("fft") }
	fmt.Println("OK: math/fft_radix2")
}
