// Package handler menyediakan HTTP REST handler untuk auth-service.
package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/repository"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/security"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/service"
)

// AuthHandler menangani seluruh endpoint HTTP `/api/v1/auth/*`.
type AuthHandler struct {
	svc *service.AuthService
}

// NewAuthHandler menginisialisasi instance AuthHandler.
func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// RegisterRoutes mendaftarkan route autentikasi ke http.ServeMux.
func (h *AuthHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/register", h.HandleRegisterTenant)
	mux.HandleFunc("POST /api/v1/auth/login", h.HandleLogin)
	mux.HandleFunc("POST /api/v1/auth/refresh", h.HandleRefreshToken)
	mux.HandleFunc("POST /api/v1/auth/logout", h.HandleLogout)
}

// HandleRegisterTenant menangani pendaftaran organisasi/toko baru beserta user Owner.
func (h *AuthHandler) HandleRegisterTenant(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")

	var input service.RegisterTenantInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		errResp := commondto.NewErrorResponse(commondto.ErrCodeValidation, "Format JSON request tidak valid", nil, reqID)
		_ = commondto.WriteJSON(w, http.StatusBadRequest, errResp)
		return
	}

	out, err := h.svc.RegisterTenant(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput), errors.Is(err, security.ErrPasswordTooShort):
			errResp := commondto.NewErrorResponse(commondto.ErrCodeValidation, err.Error(), nil, reqID)
			_ = commondto.WriteJSON(w, http.StatusBadRequest, errResp)
		case errors.Is(err, repository.ErrDuplicateEmail), errors.Is(err, repository.ErrDuplicateTenant):
			errResp := commondto.NewErrorResponse(commondto.ErrCodeConflict, err.Error(), nil, reqID)
			_ = commondto.WriteJSON(w, http.StatusConflict, errResp)
		default:
			errResp := commondto.NewErrorResponse(commondto.ErrCodeInternalServer, "Gagal mendaftarkan tenant baru", nil, reqID)
			_ = commondto.WriteJSON(w, http.StatusInternalServerError, errResp)
		}
		return
	}

	resp := commondto.NewSuccessResponse("Organisasi dan akun Owner berhasil didaftarkan", out, reqID)
	_ = commondto.WriteJSON(w, http.StatusCreated, resp)
}

// HandleLogin menangani autentikasi user dan penerbitan Dual-Token JWT.
func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")

	var input service.LoginInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		errResp := commondto.NewErrorResponse(commondto.ErrCodeValidation, "Format JSON request tidak valid", nil, reqID)
		_ = commondto.WriteJSON(w, http.StatusBadRequest, errResp)
		return
	}

	out, err := h.svc.Login(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			errResp := commondto.NewErrorResponse(commondto.ErrCodeUnauthorized, "Email atau password tidak sesuai", nil, reqID)
			_ = commondto.WriteJSON(w, http.StatusUnauthorized, errResp)
		case errors.Is(err, service.ErrAccountInactive):
			errResp := commondto.NewErrorResponse(commondto.ErrCodeForbidden, "Akun pengguna sedang dinonaktifkan", nil, reqID)
			_ = commondto.WriteJSON(w, http.StatusForbidden, errResp)
		default:
			errResp := commondto.NewErrorResponse(commondto.ErrCodeInternalServer, "Gagal memproses autentikasi", nil, reqID)
			_ = commondto.WriteJSON(w, http.StatusInternalServerError, errResp)
		}
		return
	}

	resp := commondto.NewSuccessResponse("Login berhasil", out, reqID)
	_ = commondto.WriteJSON(w, http.StatusOK, resp)
}

// HandleRefreshToken merotasi Refresh Token dan mengembalikan pasangan token baru.
func (h *AuthHandler) HandleRefreshToken(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")

	var input service.RefreshTokenInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || strings.TrimSpace(input.RefreshToken) == "" {
		errResp := commondto.NewErrorResponse(commondto.ErrCodeValidation, "Field refresh_token wajib diisi", nil, reqID)
		_ = commondto.WriteJSON(w, http.StatusBadRequest, errResp)
		return
	}

	pair, err := h.svc.RefreshToken(r.Context(), input.RefreshToken)
	if err != nil {
		errResp := commondto.NewErrorResponse(commondto.ErrCodeUnauthorized, "Sesi refresh token tidak valid atau sudah dirotasi", nil, reqID)
		_ = commondto.WriteJSON(w, http.StatusUnauthorized, errResp)
		return
	}

	resp := commondto.NewSuccessResponse("Token berhasil diperbarui", pair, reqID)
	_ = commondto.WriteJSON(w, http.StatusOK, resp)
}

// HandleLogout mencabut sesi Refresh Token dan mem-blacklist Access Token saat ini.
func (h *AuthHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	accessToken := extractBearerToken(r)

	var input service.LogoutInput
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&input)
	}

	_ = h.svc.Logout(r.Context(), accessToken, input.RefreshToken)

	resp := commondto.NewSuccessResponse("Sesi login berhasil diakhiri dan token telah dicabut", map[string]bool{
		"revoked": true,
	}, reqID)
	_ = commondto.WriteJSON(w, http.StatusOK, resp)
}

func extractBearerToken(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(auth) > 7 && strings.EqualFold(auth[:7], "bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}
