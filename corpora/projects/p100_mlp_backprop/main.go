package main

import (
	"fmt"
	"math"
	"math/rand"
)

type Layer struct {
	inDim, outDim int
	w             []float64 // outDim x inDim
	b             []float64 // outDim
	mw, vw        []float64 // Adam moments for w
	mb, vb        []float64 // Adam moments for b
	// Forward cache
	lastIn  []float64
	lastPre []float64
	lastOut []float64
	// Gradients
	dw []float64
	db []float64
}

type MLP struct {
	layers []*Layer
	step   int
}

func NewMLP(sizes []int, seed int64) *MLP {
	rng := rand.New(rand.NewSource(seed))
	mlp := &MLP{layers: make([]*Layer, len(sizes)-1)}
	for i := 0; i < len(sizes)-1; i++ {
		inD, outD := sizes[i], sizes[i+1]
		scale := math.Sqrt(2.0 / float64(inD+outD))
		l := &Layer{
			inDim:   inD,
			outDim:  outD,
			w:       make([]float64, outD*inD),
			b:       make([]float64, outD),
			mw:      make([]float64, outD*inD),
			vw:      make([]float64, outD*inD),
			mb:      make([]float64, outD),
			vb:      make([]float64, outD),
			lastPre: make([]float64, outD),
			lastOut: make([]float64, outD),
			dw:      make([]float64, outD*inD),
			db:      make([]float64, outD),
		}
		for j := range l.w {
			l.w[j] = rng.NormFloat64() * scale
		}
		mlp.layers[i] = l
	}
	return mlp
}

func sigmoid(x float64) float64 {
	if x >= 0 {
		return 1.0 / (1.0 + math.Exp(-x))
	}
	e := math.Exp(x)
	return e / (1.0 + e)
}

func (m *MLP) Forward(x []float64) []float64 {
	cur := x
	for li, l := range m.layers {
		l.lastIn = cur
		isLast := li == len(m.layers)-1
		for o := 0; o < l.outDim; o++ {
			sum := l.b[o]
			row := l.w[o*l.inDim : (o+1)*l.inDim]
			for i := 0; i < l.inDim; i++ {
				sum += row[i] * cur[i]
			}
			l.lastPre[o] = sum
			if isLast {
				l.lastOut[o] = sigmoid(sum)
			} else {
				l.lastOut[o] = math.Tanh(sum)
			}
		}
		cur = l.lastOut
	}
	return cur
}

func (m *MLP) ZeroGrad() {
	for _, l := range m.layers {
		for i := range l.dw {
			l.dw[i] = 0
		}
		for i := range l.db {
			l.db[i] = 0
		}
	}
}

// Backward accumulates gradients for binary cross-entropy loss on single output.
func (m *MLP) Backward(target float64) float64 {
	last := m.layers[len(m.layers)-1]
	pred := last.lastOut[0]
	const eps = 1e-12
	p := math.Max(eps, math.Min(1-eps, pred))
	loss := -(target*math.Log(p) + (1-target)*math.Log(1-p))

	// dL/dz for BCE + sigmoid is simply (pred - target)
	delta := []float64{pred - target}

	for li := len(m.layers) - 1; li >= 0; li-- {
		l := m.layers[li]
		prevDelta := make([]float64, l.inDim)
		for o := 0; o < l.outDim; o++ {
			d := delta[o]
			l.db[o] += d
			row := l.w[o*l.inDim : (o+1)*l.inDim]
			drow := l.dw[o*l.inDim : (o+1)*l.inDim]
			for i := 0; i < l.inDim; i++ {
				drow[i] += d * l.lastIn[i]
				prevDelta[i] += d * row[i]
			}
		}
		if li > 0 {
			prevL := m.layers[li-1]
			for i := range prevDelta {
				y := prevL.lastOut[i]
				prevDelta[i] *= (1 - y*y) // tanh'
			}
		}
		delta = prevDelta
	}
	return loss
}

func (m *MLP) AdamStep(lr float64, batchSize int) {
	m.step++
	const beta1, beta2, eps = 0.9, 0.999, 1e-8
	bc1 := 1.0 - math.Pow(beta1, float64(m.step))
	bc2 := 1.0 - math.Pow(beta2, float64(m.step))
	invB := 1.0 / float64(batchSize)

	for _, l := range m.layers {
		for i := range l.w {
			g := l.dw[i] * invB
			l.mw[i] = beta1*l.mw[i] + (1-beta1)*g
			l.vw[i] = beta2*l.vw[i] + (1-beta2)*g*g
			mHat := l.mw[i] / bc1
			vHat := l.vw[i] / bc2
			l.w[i] -= lr * mHat / (math.Sqrt(vHat) + eps)
		}
		for i := range l.b {
			g := l.db[i] * invB
			l.mb[i] = beta1*l.mb[i] + (1-beta1)*g
			l.vb[i] = beta2*l.vb[i] + (1-beta2)*g*g
			mHat := l.mb[i] / bc1
			vHat := l.vb[i] / bc2
			l.b[i] -= lr * mHat / (math.Sqrt(vHat) + eps)
		}
	}
}

func gradientCheck() {
	net := NewMLP([]int{2, 4, 1}, 1001)
	x := []float64{0.6, -0.4}
	y := 1.0
	net.ZeroGrad()
	net.Forward(x)
	net.Backward(y)

	const h = 1e-6
	for _, l := range net.layers {
		for i := range l.w {
			orig := l.w[i]
			l.w[i] = orig + h
			p1 := net.Forward(x)[0]
			l1 := -(y*math.Log(p1) + (1-y)*math.Log(1-p1))
			l.w[i] = orig - h
			p2 := net.Forward(x)[0]
			l2 := -(y*math.Log(p2) + (1-y)*math.Log(1-p2))
			l.w[i] = orig
			numGrad := (l1 - l2) / (2 * h)
			if math.Abs(numGrad-l.dw[i]) > 1e-5 {
				panic(fmt.Sprintf("grad check failed: num=%.6f ana=%.6f", numGrad, l.dw[i]))
			}
		}
	}
}

func main() {
	// 1. Finite-difference gradient verification
	gradientCheck()

	// 2. Solve XOR
	xorX := [][]float64{{0, 0}, {0, 1}, {1, 0}, {1, 1}}
	xorY := []float64{0, 1, 1, 0}
	xorNet := NewMLP([]int{2, 8, 1}, 100)
	var finalLoss float64
	for epoch := 0; epoch < 600; epoch++ {
		xorNet.ZeroGrad()
		loss := 0.0
		for i := range xorX {
			xorNet.Forward(xorX[i])
			loss += xorNet.Backward(xorY[i])
		}
		xorNet.AdamStep(0.03, len(xorX))
		finalLoss = loss / float64(len(xorX))
	}
	if finalLoss > 0.02 {
		panic(fmt.Sprintf("XOR did not converge: loss=%.4f", finalLoss))
	}
	for i := range xorX {
		pred := xorNet.Forward(xorX[i])[0]
		if math.Abs(pred-xorY[i]) > 0.05 {
			panic(fmt.Sprintf("XOR prediction wrong at %v: got %.3f want %.0f", xorX[i], pred, xorY[i]))
		}
	}

	// 3. Solve non-linear 2D concentric circles classification
	rng := rand.New(rand.NewSource(1002))
	const N = 80
	dataX := make([][]float64, N)
	dataY := make([]float64, N)
	for i := 0; i < N; i++ {
		ang := rng.Float64() * 2 * math.Pi
		var r float64
		if i < N/2 {
			r = 0.1 + rng.Float64()*0.35
			dataY[i] = 0
		} else {
			r = 0.8 + rng.Float64()*0.35
			dataY[i] = 1
		}
		dataX[i] = []float64{r * math.Cos(ang), r * math.Sin(ang)}
	}
	circNet := NewMLP([]int{2, 10, 6, 1}, 1003)
	for epoch := 0; epoch < 400; epoch++ {
		circNet.ZeroGrad()
		for i := range dataX {
			circNet.Forward(dataX[i])
			circNet.Backward(dataY[i])
		}
		circNet.AdamStep(0.025, N)
	}
	correct := 0
	for i := range dataX {
		pred := 0.0
		if circNet.Forward(dataX[i])[0] >= 0.5 {
			pred = 1.0
		}
		if pred == dataY[i] {
			correct++
		}
	}
	if correct < N-2 {
		panic(fmt.Sprintf("2D circle classification accuracy too low: %d/%d", correct, N))
	}

	fmt.Println("OK: projects/p100_mlp_backprop")
}
