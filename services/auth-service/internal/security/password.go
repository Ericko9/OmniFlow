// Package security menyediakan utilitas kriptografi untuk password hashing dan Dual-Token JWT.
package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	defaultIterations = 10000
	saltByteLength    = 16
	keyByteLength     = 32
)

var (
	ErrPasswordTooShort = errors.New("password must be at least 8 characters")
	ErrInvalidHashFmt   = errors.New("invalid password hash format")
)

// HashPassword menghasilkan salted password hash menggunakan PBKDF2-HMAC-SHA256.
func HashPassword(plain string) (string, error) {
	if len(plain) < 8 {
		return "", ErrPasswordTooShort
	}

	salt := make([]byte, saltByteLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed to generate random salt: %w", err)
	}

	derived := pbkdf2SHA256([]byte(plain), salt, defaultIterations, keyByteLength)
	saltB64 := base64.RawStdEncoding.EncodeToString(salt)
	hashB64 := base64.RawStdEncoding.EncodeToString(derived)

	return fmt.Sprintf("$omniflow-pbkdf2$i=%d$%s$%s", defaultIterations, saltB64, hashB64), nil
}

// VerifyPassword membandingkan plain password terhadap encoded hash dalam waktu konstan (constant-time).
func VerifyPassword(plain, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 5 || parts[1] != "omniflow-pbkdf2" {
		return false, ErrInvalidHashFmt
	}

	iterStr := strings.TrimPrefix(parts[2], "i=")
	iterations, err := strconv.Atoi(iterStr)
	if err != nil || iterations < 1000 {
		return false, ErrInvalidHashFmt
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return false, ErrInvalidHashFmt
	}

	expectedKey, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, ErrInvalidHashFmt
	}

	candidateKey := pbkdf2SHA256([]byte(plain), salt, iterations, len(expectedKey))
	return subtle.ConstantTimeCompare(candidateKey, expectedKey) == 1, nil
}

func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	prf := hmac.New(sha256.New, password)
	hashLen := prf.Size()
	numBlocks := (keyLen + hashLen - 1) / hashLen

	var buf [4]byte
	dk := make([]byte, 0, numBlocks*hashLen)
	u := make([]byte, hashLen)

	for block := 1; block <= numBlocks; block++ {
		prf.Reset()
		prf.Write(salt)
		buf[0] = byte(block >> 24)
		buf[1] = byte(block >> 16)
		buf[2] = byte(block >> 8)
		buf[3] = byte(block)
		prf.Write(buf[:4])
		dk = prf.Sum(dk)
		t := dk[len(dk)-hashLen:]
		copy(u, t)

		for n := 2; n <= iter; n++ {
			prf.Reset()
			prf.Write(u)
			u = u[:0]
			u = prf.Sum(u)
			for x := range u {
				t[x] ^= u[x]
			}
		}
	}
	return dk[:keyLen]
}
