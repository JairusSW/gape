package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
)

// HKDFExtract implements RFC 5869 Extract using SHA-256.
func HKDFExtract(salt, ikm []byte) []byte {
	if len(salt) == 0 {
		salt = make([]byte, sha256.Size)
	}
	mac := hmac.New(sha256.New, salt)
	mac.Write(ikm)
	return mac.Sum(nil)
}

// HKDFExpand implements RFC 5869 Expand using SHA-256.
func HKDFExpand(prk, info []byte, length int) []byte {
	var out []byte
	var prev []byte
	for counter := byte(1); len(out) < length; counter++ {
		mac := hmac.New(sha256.New, prk)
		mac.Write(prev)
		mac.Write(info)
		mac.Write([]byte{counter})
		prev = mac.Sum(nil)
		out = append(out, prev...)
	}
	return out[:length]
}

type Envelope struct {
	KeyVersion uint32
	WrapSalt   []byte
	WrapNonce  []byte
	WrappedDEK []byte
	DataNonce  []byte
	Ciphertext []byte
}

type KMS struct {
	activeVersion uint32
	masters       map[uint32][]byte
}

func NewKMS() *KMS {
	return &KMS{masters: make(map[uint32][]byte)}
}

func (k *KMS) AddMasterKey(version uint32, master []byte) {
	k.masters[version] = append([]byte(nil), master...)
	if version > k.activeVersion {
		k.activeVersion = version
	}
}

func (k *KMS) deriveKEK(version uint32, salt, aad []byte) ([]byte, error) {
	master, ok := k.masters[version]
	if !ok {
		return nil, fmt.Errorf("unknown key version %d", version)
	}
	prk := HKDFExtract(salt, master)
	var info bytes.Buffer
	info.WriteString("aead-envelope-kek-v1:")
	_ = binary.Write(&info, binary.BigEndian, version)
	info.Write(aad)
	return HKDFExpand(prk, info.Bytes(), 32), nil
}

func gcmSeal(key, nonce, plaintext, aad []byte) ([]byte, error) {
	blk, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, err
	}
	return aead.Seal(nil, nonce, plaintext, aad), nil
}

func gcmOpen(key, nonce, ciphertext, aad []byte) ([]byte, error) {
	blk, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, err
	}
	return aead.Open(nil, nonce, ciphertext, aad)
}

func (k *KMS) Encrypt(plaintext, aad []byte) (Envelope, error) {
	dek := make([]byte, 32)
	wrapSalt := make([]byte, 16)
	wrapNonce := make([]byte, 12)
	dataNonce := make([]byte, 12)
	for _, b := range [][]byte{dek, wrapSalt, wrapNonce, dataNonce} {
		if _, err := io.ReadFull(rand.Reader, b); err != nil {
			return Envelope{}, err
		}
	}

	kek, err := k.deriveKEK(k.activeVersion, wrapSalt, aad)
	if err != nil {
		return Envelope{}, err
	}
	wrappedDEK, err := gcmSeal(kek, wrapNonce, dek, aad)
	if err != nil {
		return Envelope{}, err
	}
	ct, err := gcmSeal(dek, dataNonce, plaintext, aad)
	if err != nil {
		return Envelope{}, err
	}
	return Envelope{
		KeyVersion: k.activeVersion,
		WrapSalt:   wrapSalt,
		WrapNonce:  wrapNonce,
		WrappedDEK: wrappedDEK,
		DataNonce:  dataNonce,
		Ciphertext: ct,
	}, nil
}

func (k *KMS) Decrypt(env Envelope, aad []byte) ([]byte, error) {
	kek, err := k.deriveKEK(env.KeyVersion, env.WrapSalt, aad)
	if err != nil {
		return nil, err
	}
	dek, err := gcmOpen(kek, env.WrapNonce, env.WrappedDEK, aad)
	if err != nil {
		return nil, fmt.Errorf("unwrap DEK: %w", err)
	}
	return gcmOpen(dek, env.DataNonce, env.Ciphertext, aad)
}

// Rewrap rotates the envelope's KEK to targetVersion without re-encrypting the payload.
func (k *KMS) Rewrap(env Envelope, targetVersion uint32, aad []byte) (Envelope, error) {
	oldKEK, err := k.deriveKEK(env.KeyVersion, env.WrapSalt, aad)
	if err != nil {
		return Envelope{}, err
	}
	dek, err := gcmOpen(oldKEK, env.WrapNonce, env.WrappedDEK, aad)
	if err != nil {
		return Envelope{}, err
	}

	newSalt := make([]byte, 16)
	newNonce := make([]byte, 12)
	_, _ = io.ReadFull(rand.Reader, newSalt)
	_, _ = io.ReadFull(rand.Reader, newNonce)

	newKEK, err := k.deriveKEK(targetVersion, newSalt, aad)
	if err != nil {
		return Envelope{}, err
	}
	newWrapped, err := gcmSeal(newKEK, newNonce, dek, aad)
	if err != nil {
		return Envelope{}, err
	}
	env.KeyVersion = targetVersion
	env.WrapSalt = newSalt
	env.WrapNonce = newNonce
	env.WrappedDEK = newWrapped
	return env, nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// 1. Verify RFC 5869 Test Case 1 for HKDF-SHA256
	ikm, _ := hex.DecodeString("0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b")
	salt, _ := hex.DecodeString("000102030405060708090a0b0c")
	info, _ := hex.DecodeString("f0f1f2f3f4f5f6f7f8f9")
	prk := HKDFExtract(salt, ikm)
	okm := HKDFExpand(prk, info, 42)
	wantOKM := "3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865"
	assert(hex.EncodeToString(okm) == wantOKM, "RFC 5869 HKDF-SHA256 vector")

	// 2. Envelope encrypt/decrypt + tamper detection + key rotation/rewrap
	kms := NewKMS()
	kms.AddMasterKey(1, bytes.Repeat([]byte{0x11}, 32))

	aad := []byte("tenant=acme;doc=42")
	plain := []byte("sensitive financial ledger payload for envelope encryption")

	env, err := kms.Encrypt(plain, aad)
	assert(err == nil && env.KeyVersion == 1, "encrypt v1")

	got, err := kms.Decrypt(env, aad)
	assert(err == nil && bytes.Equal(got, plain), "decrypt v1")

	// Wrong AAD must fail
	_, err = kms.Decrypt(env, []byte("tenant=other;doc=42"))
	assert(err != nil, "wrong AAD rejected")

	// Tampered ciphertext must fail
	badEnv := env
	badEnv.Ciphertext = append([]byte(nil), env.Ciphertext...)
	badEnv.Ciphertext[0] ^= 0xFF
	_, err = kms.Decrypt(badEnv, aad)
	assert(err != nil, "tampered ciphertext rejected")

	// Rotate master key to v2, rewrap envelope, delete v1, verify decryption still works
	kms.AddMasterKey(2, bytes.Repeat([]byte{0x22}, 32))
	rewrapped, err := kms.Rewrap(env, 2, aad)
	assert(err == nil && rewrapped.KeyVersion == 2, "rewrap v2")
	assert(bytes.Equal(rewrapped.Ciphertext, env.Ciphertext), "payload ciphertext unchanged")

	delete(kms.masters, 1)
	got2, err := kms.Decrypt(rewrapped, aad)
	assert(err == nil && bytes.Equal(got2, plain), "decrypt after v1 retired")

	fmt.Println("OK: projects/p069_aead_envelope")
}
