package main

import (
	"bytes"
	"fmt"
)

// GF(256) arithmetic with AES irreducible polynomial 0x11b
var (
	gfExp [512]byte
	gfLog [256]byte
)

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(x)
		gfLog[x] = byte(i)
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

func gfInv(a byte) byte {
	if a == 0 {
		panic("gf256 zero inverse")
	}
	return gfExp[255-int(gfLog[a])]
}

type matrix struct {
	rows, cols int
	data       []byte
}

func newMatrix(r, c int) matrix {
	return matrix{rows: r, cols: c, data: make([]byte, r*c)}
}

func (m matrix) at(r, c int) byte      { return m.data[r*m.cols+c] }
func (m matrix) set(r, c int, v byte)  { m.data[r*m.cols+c] = v }

func invertMatrix(m matrix) (matrix, error) {
	n := m.rows
	if n != m.cols {
		return matrix{}, fmt.Errorf("non-square matrix")
	}
	aug := newMatrix(n, 2*n)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			aug.set(r, c, m.at(r, c))
		}
		aug.set(r, n+r, 1)
	}
	for col := 0; col < n; col++ {
		pivot := -1
		for r := col; r < n; r++ {
			if aug.at(r, col) != 0 {
				pivot = r
				break
			}
		}
		if pivot < 0 {
			return matrix{}, fmt.Errorf("singular matrix")
		}
		if pivot != col {
			for c := 0; c < 2*n; c++ {
				a, b := aug.at(col, c), aug.at(pivot, c)
				aug.set(col, c, b)
				aug.set(pivot, c, a)
			}
		}
		invP := gfInv(aug.at(col, col))
		for c := 0; c < 2*n; c++ {
			aug.set(col, c, gfMul(aug.at(col, c), invP))
		}
		for r := 0; r < n; r++ {
			if r == col {
				continue
			}
			f := aug.at(r, col)
			if f == 0 {
				continue
			}
			for c := 0; c < 2*n; c++ {
				aug.set(r, c, aug.at(r, c)^gfMul(f, aug.at(col, c)))
			}
		}
	}
	inv := newMatrix(n, n)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			inv.set(r, c, aug.at(r, n+c))
		}
	}
	return inv, nil
}

type RSEncoder struct {
	DataShards   int
	ParityShards int
	encMatrix    matrix // (K+M) x K systematic Cauchy matrix
}

func NewRSEncoder(k, m int) *RSEncoder {
	total := k + m
	mat := newMatrix(total, k)
	// Top K rows = identity matrix (systematic)
	for i := 0; i < k; i++ {
		mat.set(i, i, 1)
	}
	// Bottom M rows = Cauchy matrix: 1 / (x_i ^ y_j) where x_i = k + i, y_j = j (all distinct in GF(256))
	for i := 0; i < m; i++ {
		for j := 0; j < k; j++ {
			mat.set(k+i, j, gfInv(byte(k+i)^byte(j)))
		}
	}
	return &RSEncoder{DataShards: k, ParityShards: m, encMatrix: mat}
}

func (rs *RSEncoder) Encode(data [][]byte) ([][]byte, error) {
	if len(data) != rs.DataShards {
		return nil, fmt.Errorf("expected %d data shards", rs.DataShards)
	}
	shardLen := len(data[0])
	total := rs.DataShards + rs.ParityShards
	shards := make([][]byte, total)
	for i := 0; i < rs.DataShards; i++ {
		shards[i] = append([]byte(nil), data[i]...)
	}
	for p := 0; p < rs.ParityShards; p++ {
		out := make([]byte, shardLen)
		row := rs.DataShards + p
		for j := 0; j < rs.DataShards; j++ {
			coeff := rs.encMatrix.at(row, j)
			src := data[j]
			for b := 0; b < shardLen; b++ {
				out[b] ^= gfMul(coeff, src[b])
			}
		}
		shards[row] = out
	}
	return shards, nil
}

func (rs *RSEncoder) Reconstruct(shards [][]byte) error {
	total := rs.DataShards + rs.ParityShards
	if len(shards) != total {
		return fmt.Errorf("expected %d shard slots", total)
	}
	var availIdx []int
	shardLen := 0
	for i, s := range shards {
		if s != nil {
			availIdx = append(availIdx, i)
			shardLen = len(s)
		}
	}
	if len(availIdx) < rs.DataShards {
		return fmt.Errorf("too few shards: have %d need %d", len(availIdx), rs.DataShards)
	}
	chosen := availIdx[:rs.DataShards]
	sub := newMatrix(rs.DataShards, rs.DataShards)
	for r, shardIdx := range chosen {
		for c := 0; c < rs.DataShards; c++ {
			sub.set(r, c, rs.encMatrix.at(shardIdx, c))
		}
	}
	inv, err := invertMatrix(sub)
	if err != nil {
		return err
	}

	// Recover all data shards
	recoveredData := make([][]byte, rs.DataShards)
	for r := 0; r < rs.DataShards; r++ {
		out := make([]byte, shardLen)
		for c := 0; c < rs.DataShards; c++ {
			coeff := inv.at(r, c)
			src := shards[chosen[c]]
			for b := 0; b < shardLen; b++ {
				out[b] ^= gfMul(coeff, src[b])
			}
		}
		recoveredData[r] = out
	}

	// Re-encode missing parity shards as well
	full, err := rs.Encode(recoveredData)
	if err != nil {
		return err
	}
	for i := range shards {
		if shards[i] == nil {
			shards[i] = full[i]
		}
	}
	return nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	rs := NewRSEncoder(6, 4) // 6 data + 4 parity = 10 shards, tolerates any 4 erasures
	data := make([][]byte, 6)
	for i := range data {
		data[i] = make([]byte, 256)
		for j := range data[i] {
			data[i][j] = byte((i*37 + j*13 + 7) & 0xFF)
		}
	}

	origShards, err := rs.Encode(data)
	assert(err == nil && len(origShards) == 10, "encode 6+4")

	// Test multiple 4-shard erasure patterns
	erasurePatterns := [][]int{
		{0, 1, 2, 3}, // 4 data shards lost
		{2, 3, 4, 5}, // last 4 data shards lost
		{0, 2, 6, 9}, // 2 data + 2 parity lost
		{1, 4, 7, 8}, // mixed
		{6, 7, 8, 9}, // all 4 parity lost
	}
	for _, lost := range erasurePatterns {
		cp := make([][]byte, 10)
		for i := range origShards {
			cp[i] = append([]byte(nil), origShards[i]...)
		}
		for _, idx := range lost {
			cp[idx] = nil
		}
		assert(rs.Reconstruct(cp) == nil, "reconstruct 4 erasures")
		for i := range origShards {
			assert(bytes.Equal(cp[i], origShards[i]), "recovered shard matches original")
		}
	}

	// Losing 5 shards must fail
	tooMany := make([][]byte, 10)
	for i := 5; i < 10; i++ {
		tooMany[i] = origShards[i]
	}
	assert(rs.Reconstruct(tooMany) != nil, "5 erasures must fail")

	fmt.Println("OK: projects/p078_reed_solomon")
}
