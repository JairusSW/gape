package main

import (
	"fmt"
	"math/big"
	"math/rand"
)

var (
	bigZero  = big.NewInt(0)
	bigOne   = big.NewInt(1)
	bigTwo   = big.NewInt(2)
	bigThree = big.NewInt(3)
)

// MillerRabin tests primality of n using the provided witnesses.
func MillerRabin(n *big.Int, witnesses []uint64) bool {
	if n.Cmp(bigTwo) < 0 {
		return false
	}
	if n.Cmp(bigTwo) == 0 || n.Cmp(bigThree) == 0 {
		return true
	}
	if n.Bit(0) == 0 {
		return false
	}
	// Write n-1 = d * 2^s
	nMinus1 := new(big.Int).Sub(n, bigOne)
	d := new(big.Int).Set(nMinus1)
	s := 0
	for d.Bit(0) == 0 {
		d.Rsh(d, 1)
		s++
	}

	a := new(big.Int)
	x := new(big.Int)
	for _, w := range witnesses {
		a.SetUint64(w)
		if a.Cmp(n) >= 0 {
			a.Mod(a, n)
		}
		if a.Sign() == 0 {
			continue
		}
		x.Exp(a, d, n)
		if x.Cmp(bigOne) == 0 || x.Cmp(nMinus1) == 0 {
			continue
		}
		composite := true
		for r := 1; r < s; r++ {
			x.Mul(x, x)
			x.Mod(x, n)
			if x.Cmp(nMinus1) == 0 {
				composite = false
				break
			}
		}
		if composite {
			return false
		}
	}
	return true
}

var mrBases = []uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37}

func randomPrime(bits int, rng *rand.Rand) *big.Int {
	nBytes := (bits + 7) / 8
	buf := make([]byte, nBytes)
	cand := new(big.Int)
	for {
		for i := range buf {
			buf[i] = byte(rng.Intn(256))
		}
		buf[0] |= 0xC0 // ensure full bit length (top 2 bits set)
		buf[nBytes-1] |= 0x01
		cand.SetBytes(buf)
		if MillerRabin(cand, mrBases) {
			return new(big.Int).Set(cand)
		}
	}
}

type RSAKey struct {
	N, E, D       *big.Int
	P, Q, DP, DQ  *big.Int
	QInv          *big.Int
}

func GenerateRSA(primeBits int, rng *rand.Rand) *RSAKey {
	e := big.NewInt(65537)
	for {
		p := randomPrime(primeBits, rng)
		q := randomPrime(primeBits, rng)
		if p.Cmp(q) == 0 {
			continue
		}
		n := new(big.Int).Mul(p, q)
		p1 := new(big.Int).Sub(p, bigOne)
		q1 := new(big.Int).Sub(q, bigOne)
		phi := new(big.Int).Mul(p1, q1)
		d := new(big.Int).ModInverse(e, phi)
		if d == nil {
			continue
		}
		return &RSAKey{
			N:    n,
			E:    e,
			D:    d,
			P:    p,
			Q:    q,
			DP:   new(big.Int).Mod(d, p1),
			DQ:   new(big.Int).Mod(d, q1),
			QInv: new(big.Int).ModInverse(q, p),
		}
	}
}

func (k *RSAKey) Encrypt(m *big.Int) *big.Int {
	return new(big.Int).Exp(m, k.E, k.N)
}

func (k *RSAKey) Decrypt(c *big.Int) *big.Int {
	return new(big.Int).Exp(c, k.D, k.N)
}

func (k *RSAKey) DecryptCRT(c *big.Int) *big.Int {
	m1 := new(big.Int).Exp(c, k.DP, k.P)
	m2 := new(big.Int).Exp(c, k.DQ, k.Q)
	h := new(big.Int).Sub(m1, m2)
	h.Mul(h, k.QInv)
	h.Mod(h, k.P)
	return h.Mul(h, k.Q).Add(h, m2)
}

// PollardRho finds a non-trivial factor of composite odd integer n.
func PollardRho(n *big.Int, rng *rand.Rand) *big.Int {
	if n.Bit(0) == 0 {
		return big.NewInt(2)
	}
	x := new(big.Int)
	y := new(big.Int)
	c := new(big.Int)
	d := new(big.Int)
	diff := new(big.Int)

	for attempt := 0; attempt < 50; attempt++ {
		x.SetUint64(uint64(rng.Int63n(1<<30) + 2))
		x.Mod(x, n)
		y.Set(x)
		c.SetUint64(uint64(rng.Int63n(1<<20) + 1))
		d.Set(bigOne)

		for d.Cmp(bigOne) == 0 {
			// f(x) = (x^2 + c) mod n
			x.Mul(x, x).Add(x, c).Mod(x, n)
			y.Mul(y, y).Add(y, c).Mod(y, n)
			y.Mul(y, y).Add(y, c).Mod(y, n)
			diff.Sub(x, y).Abs(diff)
			d.GCD(nil, nil, diff, n)
		}
		if d.Cmp(n) != 0 {
			return new(big.Int).Set(d)
		}
	}
	panic("PollardRho failed to find factor")
}

func Factorize(n *big.Int, rng *rand.Rand) []*big.Int {
	var factors []*big.Int
	var rec func(m *big.Int)
	rec = func(m *big.Int) {
		if m.Cmp(bigOne) <= 0 {
			return
		}
		if MillerRabin(m, mrBases) {
			factors = append(factors, new(big.Int).Set(m))
			return
		}
		f := PollardRho(m, rng)
		q := new(big.Int).Quo(m, f)
		rec(f)
		rec(q)
	}
	rec(new(big.Int).Set(n))
	return factors
}

func main() {
	rng := rand.New(rand.NewSource(107))

	// 1. Verify Miller-Rabin rejects Carmichael numbers and accepts known primes
	carmichaels := []int64{561, 1105, 1729, 2465, 2821, 6601, 8911}
	for _, c := range carmichaels {
		if MillerRabin(big.NewInt(c), mrBases) {
			panic(fmt.Sprintf("MillerRabin falsely accepted Carmichael %d", c))
		}
	}
	knownPrimes := []int64{2, 3, 5, 97, 7919, 1000000007, 1000000009, 2147483647}
	for _, p := range knownPrimes {
		if !MillerRabin(big.NewInt(p), mrBases) {
			panic(fmt.Sprintf("MillerRabin rejected prime %d", p))
		}
	}

	// 2. RSA 512-bit keygen (two 256-bit primes), encrypt, decrypt, CRT decrypt, & homomorphic property
	key := GenerateRSA(256, rng)
	msgs := []string{"Hello, RSA!", "Antigravity pure Go stdlib", "1234567890"}
	for _, s := range msgs {
		m := new(big.Int).SetBytes([]byte(s))
		ct := key.Encrypt(m)
		pt := key.Decrypt(ct)
		ptCRT := key.DecryptCRT(ct)
		if pt.Cmp(m) != 0 || ptCRT.Cmp(m) != 0 {
			panic("RSA decrypt mismatch")
		}
	}
	// Multiplicative homomorphism: E(m1)*E(m2) mod N == E(m1*m2 mod N)
	m1 := big.NewInt(1234567)
	m2 := big.NewInt(89101112)
	c1 := key.Encrypt(m1)
	c2 := key.Encrypt(m2)
	cProd := new(big.Int).Mod(new(big.Int).Mul(c1, c2), key.N)
	mProd := new(big.Int).Mul(m1, m2)
	if key.DecryptCRT(cProd).Cmp(mProd) != 0 {
		panic("RSA homomorphic property failed")
	}

	// 3. Pollard's Rho factorization of large semiprimes and composites
	targets := []*big.Int{
		new(big.Int).Mul(big.NewInt(1000000007), big.NewInt(1000000009)), // 60-bit semiprime
		big.NewInt(10403 * 8051),                                         // 4 prime factors
		new(big.Int).Mul(big.NewInt(4294967311), big.NewInt(104729)),
	}
	for _, target := range targets {
		fs := Factorize(target, rng)
		if len(fs) < 2 {
			panic("expected multiple prime factors")
		}
		prod := big.NewInt(1)
		for _, f := range fs {
			if !MillerRabin(f, mrBases) {
				panic("non-prime factor returned")
			}
			prod.Mul(prod, f)
		}
		if prod.Cmp(target) != 0 {
			panic("factor product mismatch")
		}
	}

	fmt.Println("OK: projects/p107_bignum_rsa")
}
