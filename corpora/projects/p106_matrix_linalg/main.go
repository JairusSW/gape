package main

import (
	"fmt"
	"math"
	"math/rand"
)

type Matrix struct {
	rows, cols int
	data       []float64
}

func NewMatrix(r, c int) *Matrix {
	return &Matrix{rows: r, cols: c, data: make([]float64, r*c)}
}

func Eye(n int) *Matrix {
	m := NewMatrix(n, n)
	for i := 0; i < n; i++ {
		m.Set(i, i, 1)
	}
	return m
}

func (m *Matrix) Clone() *Matrix {
	cp := make([]float64, len(m.data))
	copy(cp, m.data)
	return &Matrix{rows: m.rows, cols: m.cols, data: cp}
}

func (m *Matrix) At(r, c int) float64     { return m.data[r*m.cols+c] }
func (m *Matrix) Set(r, c int, v float64) { m.data[r*m.cols+c] = v }

func (m *Matrix) Transpose() *Matrix {
	t := NewMatrix(m.cols, m.rows)
	for r := 0; r < m.rows; r++ {
		for c := 0; c < m.cols; c++ {
			t.Set(c, r, m.At(r, c))
		}
	}
	return t
}

func (m *Matrix) Mul(o *Matrix) *Matrix {
	if m.cols != o.rows {
		panic("dimension mismatch in Mul")
	}
	res := NewMatrix(m.rows, o.cols)
	for i := 0; i < m.rows; i++ {
		for k := 0; k < m.cols; k++ {
			aik := m.At(i, k)
			for j := 0; j < o.cols; j++ {
				res.data[i*res.cols+j] += aik * o.At(k, j)
			}
		}
	}
	return res
}

func (m *Matrix) MaxDiff(o *Matrix) float64 {
	if m.rows != o.rows || m.cols != o.cols {
		panic("dimension mismatch in MaxDiff")
	}
	best := 0.0
	for i := range m.data {
		if d := math.Abs(m.data[i] - o.data[i]); d > best {
			best = d
		}
	}
	return best
}

// LU computes PA = LU using partial pivoting.
func (m *Matrix) LU() (L, U *Matrix, perm []int, sign int, ok bool) {
	if m.rows != m.cols {
		panic("LU requires square matrix")
	}
	n := m.rows
	U = m.Clone()
	L = Eye(n)
	perm = make([]int, n)
	for i := range perm {
		perm[i] = i
	}
	sign = 1

	for k := 0; k < n; k++ {
		piv := k
		maxV := math.Abs(U.At(k, k))
		for r := k + 1; r < n; r++ {
			if v := math.Abs(U.At(r, k)); v > maxV {
				maxV = v
				piv = r
			}
		}
		if maxV < 1e-12 {
			return nil, nil, nil, 0, false
		}
		if piv != k {
			perm[k], perm[piv] = perm[piv], perm[k]
			sign = -sign
			for c := 0; c < n; c++ {
				uk, up := U.At(k, c), U.At(piv, c)
				U.Set(k, c, up)
				U.Set(piv, c, uk)
			}
			for c := 0; c < k; c++ {
				lk, lp := L.At(k, c), L.At(piv, c)
				L.Set(k, c, lp)
				L.Set(piv, c, lk)
			}
		}
		for r := k + 1; r < n; r++ {
			f := U.At(r, k) / U.At(k, k)
			L.Set(r, k, f)
			U.Set(r, k, 0)
			for c := k + 1; c < n; c++ {
				U.Set(r, c, U.At(r, c)-f*U.At(k, c))
			}
		}
	}
	return L, U, perm, sign, true
}

func (m *Matrix) Determinant() float64 {
	_, U, _, sign, ok := m.LU()
	if !ok {
		return 0
	}
	det := float64(sign)
	for i := 0; i < m.rows; i++ {
		det *= U.At(i, i)
	}
	return det
}

func solveLU(L, U *Matrix, perm []int, b []float64) []float64 {
	n := len(b)
	y := make([]float64, n)
	for i := 0; i < n; i++ {
		s := b[perm[i]]
		for j := 0; j < i; j++ {
			s -= L.At(i, j) * y[j]
		}
		y[i] = s
	}
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		s := y[i]
		for j := i + 1; j < n; j++ {
			s -= U.At(i, j) * x[j]
		}
		x[i] = s / U.At(i, i)
	}
	return x
}

func (m *Matrix) Inverse() (*Matrix, bool) {
	L, U, perm, _, ok := m.LU()
	if !ok {
		return nil, false
	}
	n := m.rows
	inv := NewMatrix(n, n)
	e := make([]float64, n)
	for col := 0; col < n; col++ {
		e[col] = 1
		x := solveLU(L, U, perm, e)
		e[col] = 0
		for row := 0; row < n; row++ {
			inv.Set(row, col, x[row])
		}
	}
	return inv, true
}

// QR computes Modified Gram-Schmidt QR decomposition of m (rows >= cols).
func (m *Matrix) QR() (*Matrix, *Matrix) {
	rows, cols := m.rows, m.cols
	Q := m.Clone()
	R := NewMatrix(cols, cols)

	for j := 0; j < cols; j++ {
		for i := 0; i < j; i++ {
			dot := 0.0
			for r := 0; r < rows; r++ {
				dot += Q.At(r, i) * Q.At(r, j)
			}
			R.Set(i, j, dot)
			for r := 0; r < rows; r++ {
				Q.Set(r, j, Q.At(r, j)-dot*Q.At(r, i))
			}
		}
		norm := 0.0
		for r := 0; r < rows; r++ {
			v := Q.At(r, j)
			norm += v * v
		}
		norm = math.Sqrt(norm)
		R.Set(j, j, norm)
		if norm > 1e-12 {
			for r := 0; r < rows; r++ {
				Q.Set(r, j, Q.At(r, j)/norm)
			}
		}
	}
	return Q, R
}

// Cholesky computes lower-triangular L such that A = L * L^T for SPD matrix A.
func (m *Matrix) Cholesky() (*Matrix, bool) {
	if m.rows != m.cols {
		return nil, false
	}
	n := m.rows
	L := NewMatrix(n, n)
	for i := 0; i < n; i++ {
		for j := 0; j <= i; j++ {
			sum := m.At(i, j)
			for k := 0; k < j; k++ {
				sum -= L.At(i, k) * L.At(j, k)
			}
			if i == j {
				if sum <= 0 {
					return nil, false
				}
				L.Set(i, j, math.Sqrt(sum))
			} else {
				L.Set(i, j, sum/L.At(j, j))
			}
		}
	}
	return L, true
}

func main() {
	rng := rand.New(rand.NewSource(106))
	const N = 8

	// Generate random well-conditioned square matrix A
	A := NewMatrix(N, N)
	for r := 0; r < N; r++ {
		for c := 0; c < N; c++ {
			A.Set(r, c, rng.NormFloat64())
		}
		A.Set(r, r, A.At(r, r)+3.0)
	}

	// 1. LU decomposition verification: P*A == L*U
	L, U, perm, _, ok := A.LU()
	if !ok {
		panic("LU failed")
	}
	PA := NewMatrix(N, N)
	for r := 0; r < N; r++ {
		for c := 0; c < N; c++ {
			PA.Set(r, c, A.At(perm[r], c))
		}
	}
	if diff := PA.MaxDiff(L.Mul(U)); diff > 1e-9 {
		panic(fmt.Sprintf("PA != LU: diff=%e", diff))
	}

	// 2. Inverse verification: A * A^-1 == I and A^-1 * A == I
	Ainv, ok := A.Inverse()
	if !ok {
		panic("Inverse failed")
	}
	I := Eye(N)
	if A.Mul(Ainv).MaxDiff(I) > 1e-9 || Ainv.Mul(A).MaxDiff(I) > 1e-9 {
		panic("A * A^-1 != I")
	}

	// Verify det(A) * det(A^-1) == 1
	detA := A.Determinant()
	detInv := Ainv.Determinant()
	if math.Abs(detA*detInv-1.0) > 1e-8 {
		panic(fmt.Sprintf("det(A)*det(A^-1) != 1: %.6f", detA*detInv))
	}

	// 3. QR decomposition verification: Q*R == A and Q^T*Q == I
	Q, R := A.QR()
	if Q.Mul(R).MaxDiff(A) > 1e-9 {
		panic("Q*R != A")
	}
	if Q.Transpose().Mul(Q).MaxDiff(I) > 1e-9 {
		panic("Q is not orthonormal")
	}
	for r := 1; r < N; r++ {
		for c := 0; c < r; c++ {
			if math.Abs(R.At(r, c)) > 1e-12 {
				panic("R is not upper triangular")
			}
		}
	}

	// 4. Cholesky decomposition on SPD matrix S = A^T * A + I
	S := A.Transpose().Mul(A)
	for i := 0; i < N; i++ {
		S.Set(i, i, S.At(i, i)+1.0)
	}
	chol, ok := S.Cholesky()
	if !ok {
		panic("Cholesky failed on SPD matrix")
	}
	if chol.Mul(chol.Transpose()).MaxDiff(S) > 1e-9 {
		panic("L*L^T != S")
	}
	// det(S) == (prod(diag(L)))^2
	cholDet := 1.0
	for i := 0; i < N; i++ {
		cholDet *= chol.At(i, i)
	}
	cholDet *= cholDet
	luDetS := S.Determinant()
	if math.Abs(cholDet-luDetS)/math.Abs(luDetS) > 1e-8 {
		panic(fmt.Sprintf("Cholesky det %.6f != LU det %.6f", cholDet, luDetS))
	}

	fmt.Println("OK: projects/p106_matrix_linalg")
}
