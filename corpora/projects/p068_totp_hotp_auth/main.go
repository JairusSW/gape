package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"hash"
	"strings"
)

func DecodeBase32Secret(s string) ([]byte, error) {
	cleaned := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
	enc := base32.StdEncoding.WithPadding(base32.NoPadding)
	return enc.DecodeString(strings.TrimRight(cleaned, "="))
}

func pow10(n int) uint32 {
	r := uint32(1)
	for i := 0; i < n; i++ {
		r *= 10
	}
	return r
}

// HOTP implements RFC 4226 dynamic truncation.
func HOTP(secret []byte, counter uint64, digits int, hFunc func() hash.Hash) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)

	mac := hmac.New(hFunc, secret)
	mac.Write(msg[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	binCode := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]) << 16) |
		(uint32(sum[offset+2]) << 8) |
		uint32(sum[offset+3])

	otp := binCode % pow10(digits)
	return fmt.Sprintf("%0*d", digits, otp)
}

// TOTP implements RFC 6238 time-based OTP.
func TOTP(secret []byte, unixSec int64, period int64, digits int, hFunc func() hash.Hash) string {
	counter := uint64(unixSec / period)
	return HOTP(secret, counter, digits, hFunc)
}

// VerifyTOTP checks code within [-skew, +skew] time steps.
func VerifyTOTP(secret []byte, code string, unixSec, period int64, digits, skew int, hFunc func() hash.Hash) bool {
	step := unixSec / period
	for delta := -skew; delta <= skew; delta++ {
		c := step + int64(delta)
		if c < 0 {
			continue
		}
		if HOTP(secret, uint64(c), digits, hFunc) == code {
			return true
		}
	}
	return false
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// 1. RFC 4226 Appendix D official HOTP test vectors
	hotpSecret := []byte("12345678901234567890")
	rfc4226 := []string{
		"755224", "287082", "359152", "969429", "338314",
		"254676", "287922", "162583", "399871", "520489",
	}
	for i, want := range rfc4226 {
		got := HOTP(hotpSecret, uint64(i), 6, sha1.New)
		assert(got == want, fmt.Sprintf("RFC 4226 counter %d: got %s want %s", i, got, want))
	}

	// 2. RFC 6238 Appendix B official TOTP test vectors (8 digits, 30s period)
	seed20 := []byte("12345678901234567890")
	seed32 := []byte("12345678901234567890123456789012")
	seed64 := []byte("1234567890123456789012345678901234567890123456789012345678901234")

	type vec struct {
		t      int64
		sha1   string
		sha256 string
		sha512 string
	}
	rfc6238 := []vec{
		{59, "94287082", "46119246", "90693936"},
		{1111111109, "07081804", "68084774", "25091201"},
		{1111111111, "14050471", "67062674", "99943326"},
		{1234567890, "89005924", "91819424", "93441116"},
		{2000000000, "69279037", "90698825", "38618901"},
		{20000000000, "65353130", "77737706", "47863826"},
	}
	for _, v := range rfc6238 {
		assert(TOTP(seed20, v.t, 30, 8, sha1.New) == v.sha1, "RFC 6238 SHA1")
		assert(TOTP(seed32, v.t, 30, 8, sha256.New) == v.sha256, "RFC 6238 SHA256")
		assert(TOTP(seed64, v.t, 30, 8, sha512.New) == v.sha512, "RFC 6238 SHA512")
	}

	// 3. Base32 secret decoding & skew window verification
	b32 := "gezd gnbv gy3t qojq gezd gnbv gy3t qojq" // Base32("12345678901234567890")
	decoded, err := DecodeBase32Secret(b32)
	assert(err == nil && string(decoded) == "12345678901234567890", "base32 decode")

	codeAt1234567890 := TOTP(decoded, 1234567890, 30, 6, sha1.New)
	assert(VerifyTOTP(decoded, codeAt1234567890, 1234567890+25, 30, 6, 1, sha1.New), "verify within +1 skew")
	assert(!VerifyTOTP(decoded, codeAt1234567890, 1234567890+90, 30, 6, 1, sha1.New), "reject outside skew")

	fmt.Println("OK: projects/p068_totp_hotp_auth")
}
