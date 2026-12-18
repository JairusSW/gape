package main

import (
	"fmt"
	"math"
)

type LPResult struct {
	Optimal   float64
	Primal    []float64
	Dual      []float64
	Unbounded bool
}

// SolveSimplex solves: max c^T x  s.t.  A x <= b, x >= 0 (assumes b >= 0).
// Uses Bland's anti-cycling pivot rule.
func SolveSimplex(A [][]float64, b, c []float64) LPResult {
	m := len(b)
	n := len(c)
	cols := n + m + 1

	// Tableau: rows 0..m-1 are constraints, row m is objective [-c | 0 | 0]
	tab := make([][]float64, m+1)
	for i := 0; i < m; i++ {
		tab[i] = make([]float64, cols)
		copy(tab[i], A[i])
		tab[i][n+i] = 1.0
		tab[i][cols-1] = b[i]
	}
	tab[m] = make([]float64, cols)
	for j := 0; j < n; j++ {
		tab[m][j] = -c[j]
	}

	basis := make([]int, m)
	for i := 0; i < m; i++ {
		basis[i] = n + i
	}

	const eps = 1e-10
	for iter := 0; iter < 10000; iter++ {
		// Entering variable (Bland's rule: lowest index with negative reduced cost)
		enter := -1
		for j := 0; j < n+m; j++ {
			if tab[m][j] < -eps {
				enter = j
				break
			}
		}
		if enter == -1 {
			break // Optimal
		}

		// Leaving variable (minimum ratio test, tie-break by smallest basis index)
		leave := -1
		bestRatio := math.Inf(1)
		for i := 0; i < m; i++ {
			if tab[i][enter] > eps {
				ratio := tab[i][cols-1] / tab[i][enter]
				if ratio < bestRatio-eps || (math.Abs(ratio-bestRatio) <= eps && (leave == -1 || basis[i] < basis[leave])) {
					bestRatio = ratio
					leave = i
				}
			}
		}
		if leave == -1 {
			return LPResult{Unbounded: true}
		}

		// Pivot around (leave, enter)
		piv := tab[leave][enter]
		for j := 0; j < cols; j++ {
			tab[leave][j] /= piv
		}
		for i := 0; i <= m; i++ {
			if i == leave {
				continue
			}
			f := tab[i][enter]
			if math.Abs(f) > eps {
				for j := 0; j < cols; j++ {
					tab[i][j] -= f * tab[leave][j]
				}
			}
		}
		basis[leave] = enter
	}

	primal := make([]float64, n)
	for i := 0; i < m; i++ {
		if basis[i] < n {
			primal[basis[i]] = tab[i][cols-1]
		}
	}
	dual := make([]float64, m)
	for i := 0; i < m; i++ {
		dual[i] = tab[m][n+i]
	}
	return LPResult{
		Optimal: tab[m][cols-1],
		Primal:  primal,
		Dual:    dual,
	}
}

func verifyKKT(A [][]float64, b, c []float64, res LPResult, expectedOpt float64) {
	const tol = 1e-6
	if res.Unbounded {
		panic("unexpected unbounded LP")
	}
	if math.Abs(res.Optimal-expectedOpt) > tol {
		panic(fmt.Sprintf("optimal mismatch: got %.6f want %.6f", res.Optimal, expectedOpt))
	}
	m, n := len(b), len(c)

	// Primal feasibility: x >= 0, Ax <= b
	pObj := 0.0
	for j := 0; j < n; j++ {
		if res.Primal[j] < -tol {
			panic("primal x < 0")
		}
		pObj += c[j] * res.Primal[j]
	}
	for i := 0; i < m; i++ {
		ax := 0.0
		for j := 0; j < n; j++ {
			ax += A[i][j] * res.Primal[j]
		}
		if ax > b[i]+tol {
			panic("primal constraint Ax <= b violated")
		}
		// Complementary slackness: y_i * (b_i - (Ax)_i) == 0
		if math.Abs(res.Dual[i]*(b[i]-ax)) > tol {
			panic("primal complementary slackness violated")
		}
	}

	// Dual feasibility: y >= 0, A^T y >= c
	dObj := 0.0
	for i := 0; i < m; i++ {
		if res.Dual[i] < -tol {
			panic("dual y < 0")
		}
		dObj += b[i] * res.Dual[i]
	}
	for j := 0; j < n; j++ {
		aty := 0.0
		for i := 0; i < m; i++ {
			aty += A[i][j] * res.Dual[i]
		}
		if aty < c[j]-tol {
			panic("dual constraint A^T y >= c violated")
		}
		// Complementary slackness: x_j * ((A^T y)_j - c_j) == 0
		if math.Abs(res.Primal[j]*(aty-c[j])) > tol {
			panic("dual complementary slackness violated")
		}
	}

	// Strong duality
	if math.Abs(pObj-dObj) > tol || math.Abs(pObj-res.Optimal) > tol {
		panic(fmt.Sprintf("strong duality failed: primal=%.6f dual=%.6f opt=%.6f", pObj, dObj, res.Optimal))
	}
}

func main() {
	// 1. Classic 2-variable production LP: max 3x + 2y s.t. x+y<=4, 2x+y<=5, y<=3 -> opt = 9 at (1, 3)
	A1 := [][]float64{{1, 1}, {2, 1}, {0, 1}}
	b1 := []float64{4, 5, 3}
	c1 := []float64{3, 2}
	verifyKKT(A1, b1, c1, SolveSimplex(A1, b1, c1), 9.0)

	// 2. Classic 3-variable CLRS LP: max 3x1 + x2 + 2x3
	// s.t. x1+x2+3x3<=30, 2x1+2x2+5x3<=24, 4x1+x2+2x3<=36 -> opt = 28 at (8, 4, 0)
	A2 := [][]float64{
		{1, 1, 3},
		{2, 2, 5},
		{4, 1, 2},
	}
	b2 := []float64{30, 24, 36}
	c2 := []float64{3, 1, 2}
	verifyKKT(A2, b2, c2, SolveSimplex(A2, b2, c2), 28.0)

	// 3. 4-variable resource allocation LP
	A3 := [][]float64{
		{2, 1, 1, 3},
		{1, 3, 1, 2},
		{1, 1, 4, 1},
		{3, 2, 2, 1},
	}
	b3 := []float64{20, 25, 30, 22}
	c3 := []float64{5, 4, 6, 3}
	res3 := SolveSimplex(A3, b3, c3)
	verifyKKT(A3, b3, c3, res3, res3.Optimal)

	// 4. Unbounded LP detection: max x1 + x2 s.t. x1 - x2 <= 1
	A4 := [][]float64{{1, -1}}
	b4 := []float64{1}
	c4 := []float64{1, 1}
	if res4 := SolveSimplex(A4, b4, c4); !res4.Unbounded {
		panic("failed to detect unbounded LP")
	}

	fmt.Println("OK: projects/p104_simplex_lp")
}
