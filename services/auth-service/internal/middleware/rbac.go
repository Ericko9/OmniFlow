// Package middleware menyediakan RBAC (Role-Based Access Control) dan JWT verification
// untuk melindungi endpoint internal auth-service.
package middleware

import (
	"context"
	"net/http"
	"strings"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/security"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/service"
)

type claimsContextKey struct{}

// ClaimsFromContext mengambil AccessTokenClaims yang telah terverifikasi dari context.
func ClaimsFromContext(ctx context.Context) (*security.AccessTokenClaims, bool) {
	c, ok := ctx.Value(claimsContextKey{}).(*security.AccessTokenClaims)
	return c, ok
}

// RequireAuth memvalidasi Bearer Access Token dan memastikan token belum di-blacklist.
func RequireAuth(svc *service.AuthService, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get("X-Request-ID")
		token := extractBearer(r)
		if token == "" {
			errResp := commondto.NewErrorResponse(
				commondto.ErrCodeUnauthorized,
				"Header Authorization Bearer token wajib disertakan",
				nil,
				reqID,
			)
			_ = commondto.WriteJSON(w, http.StatusUnauthorized, errResp)
			return
		}

		claims, err := svc.ValidateAccessToken(r.Context(), token)
		if err != nil {
			errResp := commondto.NewErrorResponse(
				commondto.ErrCodeUnauthorized,
				"Token autentikasi tidak valid, kedaluwarsa, atau telah dicabut (blacklisted)",
				nil,
				reqID,
			)
			_ = commondto.WriteJSON(w, http.StatusUnauthorized, errResp)
			return
		}

		ctx := context.WithValue(r.Context(), claimsContextKey{}, claims)
		next(w, r.WithContext(ctx))
	}
}

// RequirePermission memverifikasi bahwa pengguna memiliki izin granular RBAC tertentu.
func RequirePermission(svc *service.AuthService, permission string, next http.HandlerFunc) http.HandlerFunc {
	return RequireAuth(svc, func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get("X-Request-ID")
		claims, ok := ClaimsFromContext(r.Context())
		if !ok || !hasPermission(claims.Permissions, permission) {
			errResp := commondto.NewErrorResponse(
				commondto.ErrCodeForbidden,
				"Anda tidak memiliki izin akses (RBAC permission) untuk melakukan operasi ini",
				map[string]any{
					"required_permission": permission,
					"user_role":           claims.Role,
				},
				reqID,
			)
			_ = commondto.WriteJSON(w, http.StatusForbidden, errResp)
			return
		}

		next(w, r)
	})
}

func hasPermission(perms []string, target string) bool {
	for _, p := range perms {
		if p == target {
			return true
		}
	}
	return false
}

func extractBearer(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(auth) > 7 && strings.EqualFold(auth[:7], "bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}
