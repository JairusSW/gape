package main

import (
	"fmt"
	"math"
	"math/cmplx"
	"math/rand"
	"sort"
)

// FFT computes the in-place iterative Radix-2 Cooley-Tukey FFT (or IFFT if invert is true).
func FFT(a []complex128, invert bool) {
	n := len(a)
	if n&(n-1) != 0 {
		panic("FFT length must be a power of 2")
	}
	// Bit-reversal permutation
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}

	sign := -2.0 * math.Pi
	if invert {
		sign = 2.0 * math.Pi
	}
	for size := 2; size <= n; size <<= 1 {
		ang := sign / float64(size)
		wlen := complex(math.Cos(ang), math.Sin(ang))
		half := size >> 1
		for i := 0; i < n; i += size {
			w := complex(1, 0)
			for j := 0; j < half; j++ {
				u := a[i+j]
				v := a[i+j+half] * w
				a[i+j] = u + v
				a[i+j+half] = u - v
				w *= wlen
			}
		}
	}

	if invert {
		invN := complex(1/float64(n), 0)
		for i := range a {
			a[i] *= invN
		}
	}
}

func naiveDFT(x []complex128) []complex128 {
	n := len(x)
	out := make([]complex128, n)
	for k := 0; k < n; k++ {
		var sum complex128
		for j := 0; j < n; j++ {
			ang := -2 * math.Pi * float64(k*j) / float64(n)
			sum += x[j] * complex(math.Cos(ang), math.Sin(ang))
		}
		out[k] = sum
	}
	return out
}

func ConvolveFFT(a, b []float64) []float64 {
	outLen := len(a) + len(b) - 1
	n := 1
	for n < outLen {
		n <<= 1
	}
	fa := make([]complex128, n)
	fb := make([]complex128, n)
	for i, v := range a {
		fa[i] = complex(v, 0)
	}
	for i, v := range b {
		fb[i] = complex(v, 0)
	}
	FFT(fa, false)
	FFT(fb, false)
	for i := range fa {
		fa[i] *= fb[i]
	}
	FFT(fa, true)
	res := make([]float64, outLen)
	for i := 0; i < outLen; i++ {
		res[i] = real(fa[i])
	}
	return res
}

type Peak struct {
	Bin int
	Mag float64
}

func DetectSpectralPeaks(signal []float64, topK int) []Peak {
	n := len(signal)
	buf := make([]complex128, n)
	for i, v := range signal {
		buf[i] = complex(v, 0)
	}
	FFT(buf, false)
	half := n / 2
	mags := make([]float64, half)
	for i := 0; i < half; i++ {
		mags[i] = cmplx.Abs(buf[i]) * 2.0 / float64(n)
	}
	var peaks []Peak
	for i := 1; i < half-1; i++ {
		if mags[i] > mags[i-1] && mags[i] > mags[i+1] && mags[i] > 0.1 {
			peaks = append(peaks, Peak{Bin: i, Mag: mags[i]})
		}
	}
	sort.Slice(peaks, func(i, j int) bool { return peaks[i].Mag > peaks[j].Mag })
	if len(peaks) > topK {
		peaks = peaks[:topK]
	}
	return peaks
}

func main() {
	rng := rand.New(rand.NewSource(105))

	// 1. Compare FFT against O(N^2) DFT on length-64 random complex signal
	const n64 = 64
	sig := make([]complex128, n64)
	for i := range sig {
		sig[i] = complex(rng.NormFloat64(), rng.NormFloat64())
	}
	dftRef := naiveDFT(sig)
	fftOut := append([]complex128(nil), sig...)
	FFT(fftOut, false)
	for i := range sig {
		if cmplx.Abs(fftOut[i]-dftRef[i]) > 1e-9 {
			panic("FFT != naive DFT")
		}
	}

	// 2. Verify Parseval's theorem & IFFT round-trip
	timeEnergy := 0.0
	for _, v := range sig {
		timeEnergy += real(v)*real(v) + imag(v)*imag(v)
	}
	freqEnergy := 0.0
	for _, v := range fftOut {
		freqEnergy += real(v)*real(v) + imag(v)*imag(v)
	}
	if math.Abs(timeEnergy-freqEnergy/float64(n64)) > 1e-9 {
		panic("Parseval's theorem violated")
	}
	FFT(fftOut, true)
	for i := range sig {
		if cmplx.Abs(fftOut[i]-sig[i]) > 1e-9 {
			panic("IFFT(FFT(x)) != x")
		}
	}

	// 3. Verify FFT convolution vs direct O(N*M) convolution
	a := make([]float64, 53)
	b := make([]float64, 41)
	for i := range a {
		a[i] = rng.Float64()*2 - 1
	}
	for i := range b {
		b[i] = rng.Float64()*2 - 1
	}
	gotConv := ConvolveFFT(a, b)
	for i := 0; i < len(a)+len(b)-1; i++ {
		want := 0.0
		for j := 0; j < len(a); j++ {
			k := i - j
			if k >= 0 && k < len(b) {
				want += a[j] * b[k]
			}
		}
		if math.Abs(gotConv[i]-want) > 1e-9 {
			panic("FFT convolution mismatch")
		}
	}

	// 4. Spectral peak detection on 3-tone composite signal
	const sampleRate = 256
	tone := make([]float64, sampleRate)
	for i := 0; i < sampleRate; i++ {
		t := float64(i) / float64(sampleRate)
		tone[i] = 3.0*math.Sin(2*math.Pi*5*t) +
			2.0*math.Cos(2*math.Pi*17*t) +
			1.2*math.Sin(2*math.Pi*43*t)
	}
	peaks := DetectSpectralPeaks(tone, 3)
	if len(peaks) != 3 {
		panic(fmt.Sprintf("expected 3 peaks, got %d", len(peaks)))
	}
	wantBins := []int{5, 17, 43}
	wantMags := []float64{3.0, 2.0, 1.2}
	for i := 0; i < 3; i++ {
		if peaks[i].Bin != wantBins[i] || math.Abs(peaks[i].Mag-wantMags[i]) > 1e-6 {
			panic(fmt.Sprintf("peak %d mismatch: got %+v want bin=%d mag=%.2f", i, peaks[i], wantBins[i], wantMags[i]))
		}
	}

	fmt.Println("OK: projects/p105_fft_dsp")
}
