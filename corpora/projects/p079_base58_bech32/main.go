package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

const b58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

var b58Index [256]int8

func init() {
	for i := range b58Index {
		b58Index[i] = -1
	}
	for i := 0; i < len(b58Alphabet); i++ {
		b58Index[b58Alphabet[i]] = int8(i)
	}
}

func Base58Encode(input []byte) string {
	x := new(big.Int).SetBytes(input)
	base := big.NewInt(58)
	zero := big.NewInt(0)
	mod := new(big.Int)
	var out []byte
	for x.Cmp(zero) > 0 {
		x.DivMod(x, base, mod)
		out = append(out, b58Alphabet[mod.Int64()])
	}
	for _, b := range input {
		if b == 0 {
			out = append(out, b58Alphabet[0])
		} else {
			break
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return string(out)
}

func Base58Decode(s string) ([]byte, error) {
	x := big.NewInt(0)
	base := big.NewInt(58)
	for i := 0; i < len(s); i++ {
		c := s[i]
		v := b58Index[c]
		if v < 0 {
			return nil, fmt.Errorf("invalid base58 char %q", c)
		}
		x.Mul(x, base)
		x.Add(x, big.NewInt(int64(v)))
	}
	decoded := x.Bytes()
	leading := 0
	for leading < len(s) && s[leading] == b58Alphabet[0] {
		leading++
	}
	out := make([]byte, leading+len(decoded))
	copy(out[leading:], decoded)
	return out, nil
}

func doubleSHA256(b []byte) [32]byte {
	h1 := sha256.Sum256(b)
	return sha256.Sum256(h1[:])
}

func Base58CheckEncode(version byte, payload []byte) string {
	buf := make([]byte, 1+len(payload)+4)
	buf[0] = version
	copy(buf[1:], payload)
	sum := doubleSHA256(buf[:1+len(payload)])
	copy(buf[1+len(payload):], sum[:4])
	return Base58Encode(buf)
}

func Base58CheckDecode(s string) (byte, []byte, error) {
	raw, err := Base58Decode(s)
	if err != nil {
		return 0, nil, err
	}
	if len(raw) < 5 {
		return 0, nil, fmt.Errorf("too short")
	}
	body := raw[:len(raw)-4]
	csum := raw[len(raw)-4:]
	sum := doubleSHA256(body)
	if !bytes.Equal(csum, sum[:4]) {
		return 0, nil, fmt.Errorf("base58check checksum mismatch")
	}
	return body[0], body[1:], nil
}

// Bech32 / Bech32m (BIP-173 / BIP-350)
const (
	bech32Charset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"
	bech32Const   = 1
	bech32mConst  = 0x2bc830a3
)

func bech32Polymod(values []byte) uint32 {
	gen := [5]uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}
	chk := uint32(1)
	for _, v := range values {
		top := chk >> 25
		chk = ((chk & 0x1ffffff) << 5) ^ uint32(v)
		for i := 0; i < 5; i++ {
			if (top>>uint(i))&1 != 0 {
				chk ^= gen[i]
			}
		}
	}
	return chk
}

func bech32HRPExpand(hrp string) []byte {
	out := make([]byte, 0, len(hrp)*2+1)
	for i := 0; i < len(hrp); i++ {
		out = append(out, hrp[i]>>5)
	}
	out = append(out, 0)
	for i := 0; i < len(hrp); i++ {
		out = append(out, hrp[i]&31)
	}
	return out
}

func Bech32Encode(hrp string, data []byte, bech32m bool) string {
	hrp = strings.ToLower(hrp)
	values := append(bech32HRPExpand(hrp), data...)
	values = append(values, 0, 0, 0, 0, 0, 0)
	c := uint32(bech32Const)
	if bech32m {
		c = bech32mConst
	}
	pm := bech32Polymod(values) ^ c
	var b strings.Builder
	b.WriteString(hrp)
	b.WriteByte('1')
	for _, d := range data {
		b.WriteByte(bech32Charset[d])
	}
	for i := 0; i < 6; i++ {
		b.WriteByte(bech32Charset[(pm>>uint(5*(5-i)))&31])
	}
	return b.String()
}

func Bech32Decode(s string) (hrp string, data []byte, isBech32m bool, err error) {
	if s != strings.ToLower(s) && s != strings.ToUpper(s) {
		return "", nil, false, fmt.Errorf("mixed case")
	}
	s = strings.ToLower(s)
	pos := strings.LastIndexByte(s, '1')
	if pos < 1 || pos+7 > len(s) {
		return "", nil, false, fmt.Errorf("invalid separator")
	}
	hrp = s[:pos]
	var vals []byte
	for i := pos + 1; i < len(s); i++ {
		idx := strings.IndexByte(bech32Charset, s[i])
		if idx < 0 {
			return "", nil, false, fmt.Errorf("invalid bech32 char")
		}
		vals = append(vals, byte(idx))
	}
	pm := bech32Polymod(append(bech32HRPExpand(hrp), vals...))
	switch pm {
	case bech32Const:
		return hrp, vals[:len(vals)-6], false, nil
	case bech32mConst:
		return hrp, vals[:len(vals)-6], true, nil
	default:
		return "", nil, false, fmt.Errorf("bech32 checksum mismatch")
	}
}

func ConvertBits(data []byte, fromBits, toBits uint, pad bool) ([]byte, error) {
	var acc uint32
	var bits uint
	var out []byte
	maxv := uint32((1 << toBits) - 1)
	for _, v := range data {
		acc = (acc << fromBits) | uint32(v)
		bits += fromBits
		for bits >= toBits {
			bits -= toBits
			out = append(out, byte((acc>>bits)&maxv))
		}
	}
	if pad {
		if bits > 0 {
			out = append(out, byte((acc<<(toBits-bits))&maxv))
		}
	} else if bits >= fromBits || ((acc<<(toBits-bits))&maxv) != 0 {
		return nil, fmt.Errorf("invalid padding")
	}
	return out, nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// 1. Base58Check: Satoshi's P2PKH hash160 test vector
	pubHash, _ := hex.DecodeString("62e907b15cbf27d5425399ebf6f0fb50ebb88f18")
	addr := Base58CheckEncode(0x00, pubHash)
	assert(addr == "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa", "Satoshi Base58Check vector: "+addr)

	ver, decHash, err := Base58CheckDecode(addr)
	assert(err == nil && ver == 0x00 && bytes.Equal(decHash, pubHash), "Base58Check decode")

	// Single-char flip must fail checksum
	badAddr := "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNb"
	_, _, err = Base58CheckDecode(badAddr)
	assert(err != nil, "Base58Check detects checksum error")

	// 2. Bech32 (BIP-173 SegWit v0 vector)
	progV0, _ := hex.DecodeString("751e76e8199196d454941c45d1b3a323f1433bd6")
	convV0, err := ConvertBits(progV0, 8, 5, true)
	assert(err == nil, "convertBits v0")
	b32Addr := Bech32Encode("bc", append([]byte{0}, convV0...), false)
	assert(b32Addr == "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4", "BIP-173 vector: "+b32Addr)

	hrp, data5, isM, err := Bech32Decode(b32Addr)
	assert(err == nil && hrp == "bc" && !isM && data5[0] == 0, "Bech32 decode v0")
	backV0, err := ConvertBits(data5[1:], 5, 8, false)
	assert(err == nil && bytes.Equal(backV0, progV0), "Bech32 round-trip v0")

	// 3. Bech32m (BIP-350 Taproot v1 vector)
	progV1, _ := hex.DecodeString("79be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798")
	convV1, err := ConvertBits(progV1, 8, 5, true)
	assert(err == nil, "convertBits v1")
	b32mAddr := Bech32Encode("bc", append([]byte{1}, convV1...), true)
	assert(b32mAddr == "bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vqzk5jj0", "BIP-350 vector: "+b32mAddr)

	hrp, data5, isM, err = Bech32Decode(b32mAddr)
	assert(err == nil && hrp == "bc" && isM && data5[0] == 1, "Bech32m decode v1")

	// Error detection: flip a character and test mixed case
	_, _, _, err = Bech32Decode("bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t5")
	assert(err != nil, "Bech32 checksum error detected")
	_, _, _, err = Bech32Decode("BC1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4")
	assert(err != nil, "Bech32 mixed case rejected")

	fmt.Println("OK: projects/p079_base58_bech32")
}
