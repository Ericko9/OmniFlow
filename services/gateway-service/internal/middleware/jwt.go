package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/packages/logger"
)

var (
	ErrMalformedToken = errors.New("malformed JWT token structure")
	ErrInvalidAlgo    = errors.New("unsupported JWT signing algorithm")
	ErrInvalidSig     = errors.New("invalid JWT signature")
	ErrTokenExpired   = errors.New("JWT token has expired")
)

// JWTClaims menyimpan klaim identitas user dan multi-tenant OmniFlow.
type JWTClaims struct {
	JTI      string `json:"jti,omitempty"`
	Sub      string `json:"sub"`
	TenantID string `json:"tenant_id"`
	OutletID string `json:"outlet_id,omitempty"`
	Role     string `json:"role"`
	Exp      int64  `json:"exp"`
	Iat      int64  `json:"iat"`
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

// SignHS256Token menandatangani JWTClaims menggunakan algoritma HMAC-SHA256.
func SignHS256Token(claims JWTClaims, secret string) (string, error) {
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

// VerifyHS256Token memvalidasi tanda tangan kriptografis dan masa berlaku token JWT.
func VerifyHS256Token(tokenStr, secret string, now time.Time) (*JWTClaims, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, ErrMalformedToken
	}

	hdrRaw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("%w: header base64 decode failed", ErrMalformedToken)
	}

	var hdr jwtHeader
	if err := json.Unmarshal(hdrRaw, &hdr); err != nil {
		return nil, fmt.Errorf("%w: header json invalid", ErrMalformedToken)
	}
	if hdr.Alg != "HS256" {
		return nil, ErrInvalidAlgo
	}

	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	expectedSig := mac.Sum(nil)

	actualSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrInvalidSig
	}

	if !hmac.Equal(actualSig, expectedSig) {
		return nil, ErrInvalidSig
	}

	payloadRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrMalformedToken
	}

	var claims JWTClaims
	if err := json.Unmarshal(payloadRaw, &claims); err != nil {
		return nil, ErrMalformedToken
	}

	if claims.Exp > 0 && now.Unix() >= claims.Exp {
		return nil, ErrTokenExpired
	}

	return &claims, nil
}

// DefaultPublicPaths adalah daftar endpoint publik yang tidak memerlukan Bearer JWT di Gateway.
var DefaultPublicPaths = map[string]bool{
	"/healthz":                       true,
	"/readyz":                        true,
	"/api/v1/auth/login":             true,
	"/api/v1/auth/register":          true,
	"/api/v1/auth/refresh":           true,
	"/api/v1/auth/openapi.yaml":      true,
	"/api/v1/auth/docs":              true,
	"/api/v1/inventory/openapi.yaml": true,
	"/api/v1/inventory/docs":         true,
	"/api/v1/payments/webhook":       true,
	"/api/v1/payments/webhook/":      true,
}

// JWTPreAuth memvalidasi Bearer JWT di level API Gateway dan menyuntikkan header identitas
// terverifikasi (X-User-ID, X-Tenant-ID, X-Outlet-ID, X-User-Role) ke downstream service.
func JWTPreAuth(secret string, publicPaths map[string]bool) func(http.Handler) http.Handler {
	if publicPaths == nil {
		publicPaths = DefaultPublicPaths
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Bersihkan header internal untuk mencegah header spoofing dari client eksternal
			r.Header.Del("X-User-ID")
			r.Header.Del("X-Tenant-ID")
			r.Header.Del("X-Outlet-ID")
			r.Header.Del("X-User-Role")

			if publicPaths[r.URL.Path] {
				next.ServeHTTP(w, r)
				return
			}

			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" || !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
				errResp := commondto.NewErrorResponse(
					commondto.ErrCodeUnauthorized,
					"Header Authorization Bearer token diperlukan untuk mengakses endpoint ini",
					nil,
					r.Header.Get("X-Request-ID"),
				)
				_ = commondto.WriteJSON(w, http.StatusUnauthorized, errResp)
				return
			}

			tokenStr := strings.TrimSpace(authHeader[7:])
			claims, err := VerifyHS256Token(tokenStr, secret, time.Now().UTC())
			if err != nil {
				errResp := commondto.NewErrorResponse(
					commondto.ErrCodeUnauthorized,
					"Token autentikasi tidak valid atau telah kedaluwarsa",
					map[string]any{"reason": err.Error()},
					r.Header.Get("X-Request-ID"),
				)
				_ = commondto.WriteJSON(w, http.StatusUnauthorized, errResp)
				return
			}

			// Suntikkan identitas yang sudah terverifikasi ke downstream microservice
			r.Header.Set("X-User-ID", claims.Sub)
			r.Header.Set("X-Tenant-ID", claims.TenantID)
			if claims.OutletID != "" {
				r.Header.Set("X-Outlet-ID", claims.OutletID)
			}
			r.Header.Set("X-User-Role", claims.Role)

			ctx := r.Context()
			ctx = logger.WithUserID(ctx, claims.Sub)
			ctx = logger.WithTenantID(ctx, claims.TenantID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
