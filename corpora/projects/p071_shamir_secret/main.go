package main

import (
	"bytes"
	"crypto/rand"
	"fmt"
)

// GF(256) with AES irreducible polynomial x^8 + x^4 + x^3 + x + 1 (0x11b)
var (
	gfExp [512]byte
	gfLog [256]byte
)

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(x)
		gfLog[x] = byte(i)
		// Multiply by generator 0x03 in GF(256)
		x2 := x << 1
		if x2&0x100 != 0 {
			x2 ^= 0x11b
		}
		x = x2 ^ x
	}
	for i := 255; i < 512; i++ {
		gfExp[i] = gfExp[i-255]
	}
}

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gfExp[int(gfLog[a])+int(gfLog[b])]
}

func gfDiv(a, b byte) byte {
	if b == 0 {
		panic("gf256 division by zero")
	}
	if a == 0 {
		return 0
	}
	return gfExp[int(gfLog[a])+255-int(gfLog[b])]
}

type Share struct {
	X byte
	Y []byte
}

func evalPoly(coeffs []byte, x byte) byte {
	// Horner's method: coeffs[0] + coeffs[1]*x + ... + coeffs[k-1]*x^(k-1)
	var acc byte
	for i := len(coeffs) - 1; i >= 0; i-- {
		acc = gfMul(acc, x) ^ coeffs[i]
	}
	return acc
}

// Split splits secret into n shares with threshold k (2 <= k <= n <= 255).
func Split(secret []byte, n, k int) ([]Share, error) {
	if k < 2 || n < k || n > 255 {
		return nil, fmt.Errorf("invalid n=%d k=%d", n, k)
	}
	shares := make([]Share, n)
	for i := 0; i < n; i++ {
		shares[i] = Share{X: byte(i + 1), Y: make([]byte, len(secret))}
	}
	coeffs := make([]byte, k)
	for bi, sb := range secret {
		coeffs[0] = sb
		if _, err := rand.Read(coeffs[1:]); err != nil {
			return nil, err
		}
		for i := 0; i < n; i++ {
			shares[i].Y[bi] = evalPoly(coeffs, shares[i].X)
		}
	}
	return shares, nil
}

// Combine reconstructs the secret from k or more shares via Lagrange interpolation at x=0.
func Combine(shares []Share) ([]byte, error) {
	if len(shares) < 2 {
		return nil, fmt.Errorf("need at least 2 shares")
	}
	length := len(shares[0].Y)
	seen := make(map[byte]bool, len(shares))
	for _, s := range shares {
		if len(s.Y) != length || s.X == 0 || seen[s.X] {
			return nil, fmt.Errorf("invalid or duplicate share")
		}
		seen[s.X] = true
	}

	// Precompute Lagrange basis weights at x=0: L_i(0) = prod_{j!=i} (x_j / (x_j ^ x_i))
	k := len(shares)
	weights := make([]byte, k)
	for i := 0; i < k; i++ {
		var num, den byte = 1, 1
		for j := 0; j < k; j++ {
			if i == j {
				continue
			}
			num = gfMul(num, shares[j].X)
			den = gfMul(den, shares[j].X^shares[i].X)
		}
		weights[i] = gfDiv(num, den)
	}

	out := make([]byte, length)
	for bi := 0; bi < length; bi++ {
		var acc byte
		for i := 0; i < k; i++ {
			acc ^= gfMul(shares[i].Y[bi], weights[i])
		}
		out[bi] = acc
	}
	return out, nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// Verify GF(256) field axioms: a * inv(a) == 1 for all nonzero a
	for a := 1; a < 256; a++ {
		inv := gfDiv(1, byte(a))
		assert(gfMul(byte(a), inv) == 1, "gf256 inverse")
	}

	secret := []byte("top-secret-master-key-for-shamir-gf256-split-0123456789")
	shares, err := Split(secret, 7, 4)
	assert(err == nil && len(shares) == 7, "split 7/4")

	// Test multiple distinct K=4 subsets and a K+1=5 subset
	subsets := [][]int{
		{0, 1, 2, 3},
		{3, 4, 5, 6},
		{0, 2, 4, 6},
		{1, 3, 5, 6},
		{0, 1, 3, 5, 6},
	}
	for _, idxs := range subsets {
		var sub []Share
		for _, idx := range idxs {
			sub = append(sub, shares[idx])
		}
		rec, err := Combine(sub)
		assert(err == nil && bytes.Equal(rec, secret), "reconstruct subset")
	}

	// K-1 = 3 shares must NOT recover the secret
	tooFew, err := Combine(shares[:3])
	assert(err == nil && !bytes.Equal(tooFew, secret), "k-1 shares cannot recover secret")

	fmt.Println("OK: projects/p071_shamir_secret")
}
