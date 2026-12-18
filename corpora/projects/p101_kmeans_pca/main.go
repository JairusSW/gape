package main

import (
	"fmt"
	"math"
	"math/rand"
)

// --- K-Means++ Clustering ---

func distSqSlice(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		d := a[i] - b[i]
		s += d * d
	}
	return s
}

func KMeansPlusPlus(data [][]float64, k, maxIter int, rng *rand.Rand) ([][]float64, []int) {
	n := len(data)
	dim := len(data[0])
	centroids := make([][]float64, k)

	// Pick first centroid uniformly
	first := rng.Intn(n)
	centroids[0] = append([]float64(nil), data[first]...)

	// K-Means++ weighted selection for remaining centroids
	minD2 := make([]float64, n)
	for c := 1; c < k; c++ {
		total := 0.0
		for i := 0; i < n; i++ {
			best := math.Inf(1)
			for j := 0; j < c; j++ {
				if d := distSqSlice(data[i], centroids[j]); d < best {
					best = d
				}
			}
			minD2[i] = best
			total += best
		}
		r := rng.Float64() * total
		acc := 0.0
		chosen := n - 1
		for i := 0; i < n; i++ {
			acc += minD2[i]
			if acc >= r {
				chosen = i
				break
			}
		}
		centroids[c] = append([]float64(nil), data[chosen]...)
	}

	labels := make([]int, n)
	for iter := 0; iter < maxIter; iter++ {
		changed := false
		for i := 0; i < n; i++ {
			bestC := 0
			bestD := distSqSlice(data[i], centroids[0])
			for c := 1; c < k; c++ {
				if d := distSqSlice(data[i], centroids[c]); d < bestD {
					bestD = d
					bestC = c
				}
			}
			if labels[i] != bestC {
				labels[i] = bestC
				changed = true
			}
		}
		if !changed && iter > 0 {
			break
		}
		sums := make([][]float64, k)
		counts := make([]int, k)
		for c := 0; c < k; c++ {
			sums[c] = make([]float64, dim)
		}
		for i, lbl := range labels {
			counts[lbl]++
			for d := 0; d < dim; d++ {
				sums[lbl][d] += data[i][d]
			}
		}
		for c := 0; c < k; c++ {
			if counts[c] > 0 {
				for d := 0; d < dim; d++ {
					centroids[c][d] = sums[c][d] / float64(counts[c])
				}
			}
		}
	}
	return centroids, labels
}

// --- Ordinary Least Squares (Normal Equations with Gaussian Elimination) ---

func solveLinear(A [][]float64, b []float64) []float64 {
	n := len(b)
	M := make([][]float64, n)
	for i := 0; i < n; i++ {
		M[i] = make([]float64, n+1)
		copy(M[i], A[i])
		M[i][n] = b[i]
	}
	for col := 0; col < n; col++ {
		piv := col
		for r := col + 1; r < n; r++ {
			if math.Abs(M[r][col]) > math.Abs(M[piv][col]) {
				piv = r
			}
		}
		M[col], M[piv] = M[piv], M[col]
		div := M[col][col]
		for c := col; c <= n; c++ {
			M[col][c] /= div
		}
		for r := 0; r < n; r++ {
			if r == col {
				continue
			}
			f := M[r][col]
			for c := col; c <= n; c++ {
				M[r][c] -= f * M[col][c]
			}
		}
	}
	x := make([]float64, n)
	for i := 0; i < n; i++ {
		x[i] = M[i][n]
	}
	return x
}

func FitOLS(X [][]float64, y []float64) []float64 {
	n := len(X)
	p := len(X[0]) + 1 // +1 for intercept term
	XtX := make([][]float64, p)
	for i := range XtX {
		XtX[i] = make([]float64, p)
	}
	Xty := make([]float64, p)
	row := make([]float64, p)
	for i := 0; i < n; i++ {
		row[0] = 1.0
		copy(row[1:], X[i])
		for a := 0; a < p; a++ {
			Xty[a] += row[a] * y[i]
			for b := 0; b < p; b++ {
				XtX[a][b] += row[a] * row[b]
			}
		}
	}
	return solveLinear(XtX, Xty)
}

// --- Gaussian Naive Bayes Classifier ---

type GaussianNB struct {
	numClasses int
	dim        int
	logPrior   []float64
	mean       [][]float64
	variance   [][]float64
}

func FitGaussianNB(X [][]float64, y []int, numClasses int) *GaussianNB {
	dim := len(X[0])
	nb := &GaussianNB{
		numClasses: numClasses,
		dim:        dim,
		logPrior:   make([]float64, numClasses),
		mean:       make([][]float64, numClasses),
		variance:   make([][]float64, numClasses),
	}
	counts := make([]int, numClasses)
	for c := 0; c < numClasses; c++ {
		nb.mean[c] = make([]float64, dim)
		nb.variance[c] = make([]float64, dim)
	}
	for i, cls := range y {
		counts[cls]++
		for d := 0; d < dim; d++ {
			nb.mean[cls][d] += X[i][d]
		}
	}
	for c := 0; c < numClasses; c++ {
		nb.logPrior[c] = math.Log(float64(counts[c]) / float64(len(X)))
		for d := 0; d < dim; d++ {
			nb.mean[c][d] /= float64(counts[c])
		}
	}
	for i, cls := range y {
		for d := 0; d < dim; d++ {
			diff := X[i][d] - nb.mean[cls][d]
			nb.variance[cls][d] += diff * diff
		}
	}
	for c := 0; c < numClasses; c++ {
		for d := 0; d < dim; d++ {
			nb.variance[c][d] = nb.variance[c][d]/float64(counts[c]) + 1e-6
		}
	}
	return nb
}

func (nb *GaussianNB) Predict(x []float64) int {
	bestCls := 0
	bestScore := math.Inf(-1)
	for c := 0; c < nb.numClasses; c++ {
		s := nb.logPrior[c]
		for d := 0; d < nb.dim; d++ {
			v := nb.variance[c][d]
			diff := x[d] - nb.mean[c][d]
			s += -0.5*math.Log(2*math.Pi*v) - (diff*diff)/(2*v)
		}
		if s > bestScore {
			bestScore = s
			bestCls = c
		}
	}
	return bestCls
}

func main() {
	rng := rand.New(rand.NewSource(101))

	// 1. K-Means++ on 3 well-separated Gaussian blobs
	trueCenters := [][]float64{{-6, -6}, {6, -5}, {0, 7}}
	var clusterX [][]float64
	var clusterY []int
	for c, center := range trueCenters {
		for i := 0; i < 60; i++ {
			pt := []float64{
				center[0] + rng.NormFloat64()*0.8,
				center[1] + rng.NormFloat64()*0.8,
			}
			clusterX = append(clusterX, pt)
			clusterY = append(clusterY, c)
		}
	}
	centroids, labels := KMeansPlusPlus(clusterX, 3, 50, rng)
	// Verify every true center is matched by a distinct learned centroid within 0.5
	used := make([]bool, 3)
	for _, tc := range trueCenters {
		matched := false
		for j, lc := range centroids {
			if !used[j] && math.Sqrt(distSqSlice(tc, lc)) < 0.5 {
				used[j] = true
				matched = true
				break
			}
		}
		if !matched {
			panic(fmt.Sprintf("K-Means++ failed to recover center %v (got %v)", tc, centroids))
		}
	}
	// Check purity: each predicted cluster should be >95% one true class
	counts := [3][3]int{}
	for i := range labels {
		counts[labels[i]][clusterY[i]]++
	}
	pure := 0
	for c := 0; c < 3; c++ {
		mx := max(counts[c][0], max(counts[c][1], counts[c][2]))
		pure += mx
	}
	if float64(pure)/float64(len(labels)) < 0.98 {
		panic("K-Means++ purity below 98%")
	}

	// 2. Ordinary Least Squares Regression: y = 3.5 + 2.0*x1 - 1.25*x2 + noise
	const regN = 120
	regX := make([][]float64, regN)
	regY := make([]float64, regN)
	for i := 0; i < regN; i++ {
		x1 := rng.Float64()*10 - 5
		x2 := rng.Float64()*10 - 5
		regX[i] = []float64{x1, x2}
		regY[i] = 3.5 + 2.0*x1 - 1.25*x2 + rng.NormFloat64()*0.2
	}
	w := FitOLS(regX, regY)
	if math.Abs(w[0]-3.5) > 0.1 || math.Abs(w[1]-2.0) > 0.1 || math.Abs(w[2]-(-1.25)) > 0.1 {
		panic(fmt.Sprintf("OLS coefficients off: got %v want [3.5 2.0 -1.25]", w))
	}

	// 3. Gaussian Naive Bayes Classifier on the 3-class dataset
	nb := FitGaussianNB(clusterX, clusterY, 3)
	testCorrect := 0
	const testN = 90
	for i := 0; i < testN; i++ {
		cls := i % 3
		tc := trueCenters[cls]
		sample := []float64{tc[0] + rng.NormFloat64()*0.9, tc[1] + rng.NormFloat64()*0.9}
		if nb.Predict(sample) == cls {
			testCorrect++
		}
	}
	if testCorrect < testN-2 {
		panic(fmt.Sprintf("GaussianNB test accuracy too low: %d/%d", testCorrect, testN))
	}

	fmt.Println("OK: projects/p101_kmeans_pca")
}
