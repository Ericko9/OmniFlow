package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidToken     = errors.New("invalid or malformed JWT token")
	ErrInvalidSignature = errors.New("invalid JWT cryptographic signature")
	ErrExpiredToken     = errors.New("JWT token has expired")
)

// AccessTokenClaims menyimpan klaim untuk Access Token berumur pendek.
type AccessTokenClaims struct {
	JTI         string   `json:"jti"`
	Sub         string   `json:"sub"`
	TenantID    string   `json:"tenant_id"`
	OutletID    string   `json:"outlet_id,omitempty"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions,omitempty"`
	Iat         int64    `json:"iat"`
	Exp         int64    `json:"exp"`
}

// RefreshTokenClaims menyimpan klaim untuk Refresh Token berumur panjang.
type RefreshTokenClaims struct {
	SID      string `json:"sid"`
	Sub      string `json:"sub"`
	TenantID string `json:"tenant_id"`
	Iat      int64  `json:"iat"`
	Exp      int64  `json:"exp"`
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

// SignToken menandatangani klaim arbitrer menggunakan HMAC-SHA256.
func SignToken(claims any, secret string) (string, error) {
	hdrBytes, err := json.Marshal(jwtHeader{Alg: "HS256", Typ: "JWT"})
	if err != nil {
		return "", err
	}
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	hdrB64 := base64.RawURLEncoding.EncodeToString(hdrBytes)
	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadBytes)
	signingInput := hdrB64 + "." + payloadB64

	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	sigB64 := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return signingInput + "." + sigB64, nil
}

// VerifyAccessToken memvalidasi AccessTokenClaims dan masa berlakunya.
func VerifyAccessToken(tokenStr, secret string, now time.Time) (*AccessTokenClaims, error) {
	rawPayload, err := verifySignatureAndExtractPayload(tokenStr, secret)
	if err != nil {
		return nil, err
	}

	var claims AccessTokenClaims
	if err := json.Unmarshal(rawPayload, &claims); err != nil {
		return nil, ErrInvalidToken
	}

	if claims.Exp > 0 && now.Unix() >= claims.Exp {
		return nil, ErrExpiredToken
	}
	return &claims, nil
}

// VerifyRefreshToken memvalidasi RefreshTokenClaims dan masa berlakunya.
func VerifyRefreshToken(tokenStr, secret string, now time.Time) (*RefreshTokenClaims, error) {
	rawPayload, err := verifySignatureAndExtractPayload(tokenStr, secret)
	if err != nil {
		return nil, err
	}

	var claims RefreshTokenClaims
	if err := json.Unmarshal(rawPayload, &claims); err != nil {
		return nil, ErrInvalidToken
	}

	if claims.Exp > 0 && now.Unix() >= claims.Exp {
		return nil, ErrExpiredToken
	}
	return &claims, nil
}

func verifySignatureAndExtractPayload(tokenStr, secret string) ([]byte, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	hdrRaw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}

	var hdr jwtHeader
	if err := json.Unmarshal(hdrRaw, &hdr); err != nil || hdr.Alg != "HS256" {
		return nil, ErrInvalidToken
	}

	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	expectedSig := mac.Sum(nil)

	actualSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrInvalidSignature
	}

	if !hmac.Equal(actualSig, expectedSig) {
		return nil, ErrInvalidSignature
	}

	payloadRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	return payloadRaw, nil
}
