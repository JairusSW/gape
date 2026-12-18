package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"
)

type Header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
	Kid string `json:"kid,omitempty"`
}

type Claims struct {
	Sub string `json:"sub,omitempty"`
	Iss string `json:"iss,omitempty"`
	Aud string `json:"aud,omitempty"`
	Exp int64  `json:"exp,omitempty"`
	Nbf int64  `json:"nbf,omitempty"`
	Iat int64  `json:"iat,omitempty"`
}

type KeyEntry struct {
	Alg    string
	Secret []byte
	Pub    *ecdsa.PublicKey
	Priv   *ecdsa.PrivateKey
}

type KeySet struct {
	keys map[string]KeyEntry
}

func NewKeySet() *KeySet { return &KeySet{keys: make(map[string]KeyEntry)} }

func (ks *KeySet) AddHMAC(kid string, secret []byte) {
	ks.keys[kid] = KeyEntry{Alg: "HS256", Secret: secret}
}

func (ks *KeySet) AddECDSA(kid string, priv *ecdsa.PrivateKey) {
	ks.keys[kid] = KeyEntry{Alg: "ES256", Priv: priv, Pub: &priv.PublicKey}
}

func b64Enc(b []byte) string          { return base64.RawURLEncoding.EncodeToString(b) }
func b64Dec(s string) ([]byte, error) { return base64.RawURLEncoding.DecodeString(s) }

func (ks *KeySet) Sign(kid string, claims Claims) (string, error) {
	k, ok := ks.keys[kid]
	if !ok {
		return "", fmt.Errorf("unknown kid %q", kid)
	}
	hb, _ := json.Marshal(Header{Alg: k.Alg, Typ: "JWT", Kid: kid})
	cb, _ := json.Marshal(claims)
	signingInput := b64Enc(hb) + "." + b64Enc(cb)

	var sig []byte
	switch k.Alg {
	case "HS256":
		mac := hmac.New(sha256.New, k.Secret)
		mac.Write([]byte(signingInput))
		sig = mac.Sum(nil)
	case "ES256":
		h := sha256.Sum256([]byte(signingInput))
		r, s, err := ecdsa.Sign(rand.Reader, k.Priv, h[:])
		if err != nil {
			return "", err
		}
		// RFC 7515 IEEE P1363 raw 64-byte r||s
		sig = make([]byte, 64)
		r.FillBytes(sig[:32])
		s.FillBytes(sig[32:])
	default:
		return "", fmt.Errorf("unsupported alg %s", k.Alg)
	}
	return signingInput + "." + b64Enc(sig), nil
}

type VerifyOpts struct {
	Now time.Time
	Iss string
	Aud string
}

func (ks *KeySet) Verify(token string, opts VerifyOpts) (Claims, Header, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, Header{}, fmt.Errorf("malformed token")
	}
	hb, err := b64Dec(parts[0])
	if err != nil {
		return Claims{}, Header{}, err
	}
	var hdr Header
	if err := json.Unmarshal(hb, &hdr); err != nil {
		return Claims{}, Header{}, err
	}
	k, ok := ks.keys[hdr.Kid]
	if !ok {
		return Claims{}, hdr, fmt.Errorf("unknown kid %q", hdr.Kid)
	}
	if hdr.Alg != k.Alg {
		return Claims{}, hdr, fmt.Errorf("alg mismatch: token=%s key=%s", hdr.Alg, k.Alg)
	}
	sig, err := b64Dec(parts[2])
	if err != nil {
		return Claims{}, hdr, err
	}
	signingInput := parts[0] + "." + parts[1]

	switch k.Alg {
	case "HS256":
		mac := hmac.New(sha256.New, k.Secret)
		mac.Write([]byte(signingInput))
		if !hmac.Equal(sig, mac.Sum(nil)) {
			return Claims{}, hdr, fmt.Errorf("invalid HS256 signature")
		}
	case "ES256":
		if len(sig) != 64 {
			return Claims{}, hdr, fmt.Errorf("invalid ES256 sig len")
		}
		r := new(big.Int).SetBytes(sig[:32])
		s := new(big.Int).SetBytes(sig[32:])
		h := sha256.Sum256([]byte(signingInput))
		if !ecdsa.Verify(k.Pub, h[:], r, s) {
			return Claims{}, hdr, fmt.Errorf("invalid ES256 signature")
		}
	default:
		return Claims{}, hdr, fmt.Errorf("unsupported alg")
	}

	cb, err := b64Dec(parts[1])
	if err != nil {
		return Claims{}, hdr, err
	}
	var c Claims
	if err := json.Unmarshal(cb, &c); err != nil {
		return Claims{}, hdr, err
	}
	now := opts.Now.Unix()
	if c.Exp != 0 && now >= c.Exp {
		return c, hdr, fmt.Errorf("token expired")
	}
	if c.Nbf != 0 && now < c.Nbf {
		return c, hdr, fmt.Errorf("token not valid yet")
	}
	if opts.Iss != "" && c.Iss != opts.Iss {
		return c, hdr, fmt.Errorf("invalid issuer")
	}
	if opts.Aud != "" && c.Aud != opts.Aud {
		return c, hdr, fmt.Errorf("invalid audience")
	}
	return c, hdr, nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	ks := NewKeySet()
	ks.AddHMAC("hmac-v1", []byte("super-secret-key-v1-32-bytes-len"))
	ks.AddHMAC("hmac-v2", []byte("rotated-secret-key-v2-32-bytes!!"))

	ecPriv1, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	assert(err == nil, "gen ecdsa 1")
	ecPriv2, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	assert(err == nil, "gen ecdsa 2")
	ks.AddECDSA("ec-v1", ecPriv1)
	ks.AddECDSA("ec-v2", ecPriv2)

	now := time.Unix(1700000000, 0)
	baseClaims := Claims{
		Sub: "user-123",
		Iss: "auth.example.com",
		Aud: "api.example.com",
		Iat: now.Unix(),
		Nbf: now.Unix() - 10,
		Exp: now.Unix() + 300,
	}
	opts := VerifyOpts{Now: now, Iss: "auth.example.com", Aud: "api.example.com"}

	// 1. HS256 sign & verify across key rotation
	t1, err := ks.Sign("hmac-v1", baseClaims)
	assert(err == nil, "sign hs256 v1")
	t2, err := ks.Sign("hmac-v2", baseClaims)
	assert(err == nil, "sign hs256 v2")

	c1, h1, err := ks.Verify(t1, opts)
	assert(err == nil && c1.Sub == "user-123" && h1.Kid == "hmac-v1", "verify hs256 v1")
	c2, h2, err := ks.Verify(t2, opts)
	assert(err == nil && c2.Sub == "user-123" && h2.Kid == "hmac-v2", "verify hs256 v2")

	// 2. ES256 sign & verify across key rotation
	te1, err := ks.Sign("ec-v1", baseClaims)
	assert(err == nil, "sign es256 v1")
	te2, err := ks.Sign("ec-v2", baseClaims)
	assert(err == nil, "sign es256 v2")
	_, _, err = ks.Verify(te1, opts)
	assert(err == nil, "verify es256 v1")
	_, _, err = ks.Verify(te2, opts)
	assert(err == nil, "verify es256 v2")

	// 3. Tampered payload rejected
	parts := strings.Split(te1, ".")
	tampered := parts[0] + "." + b64Enc([]byte(`{"sub":"admin","iss":"auth.example.com","aud":"api.example.com"}`)) + "." + parts[2]
	_, _, err = ks.Verify(tampered, opts)
	assert(err != nil, "tampered token must fail")

	// 4. Expired / NBF / wrong iss / wrong aud rejected
	_, _, err = ks.Verify(t1, VerifyOpts{Now: now.Add(400 * time.Second), Iss: opts.Iss, Aud: opts.Aud})
	assert(err != nil, "expired must fail")
	_, _, err = ks.Verify(t1, VerifyOpts{Now: now.Add(-60 * time.Second), Iss: opts.Iss, Aud: opts.Aud})
	assert(err != nil, "nbf must fail")
	_, _, err = ks.Verify(t1, VerifyOpts{Now: now, Iss: "wrong.iss", Aud: opts.Aud})
	assert(err != nil, "iss mismatch must fail")
	_, _, err = ks.Verify(t1, VerifyOpts{Now: now, Iss: opts.Iss, Aud: "wrong.aud"})
	assert(err != nil, "aud mismatch must fail")

	fmt.Println("OK: projects/p067_jwt_jws_lib")
}
