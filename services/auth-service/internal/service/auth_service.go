// Package service mengimplementasikan logika bisnis Multi-Tenant Auth & RBAC.
package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/Ericko9/OmniFlow/services/auth-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/domain"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/repository"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/security"
)

var (
	ErrInvalidInput       = errors.New("invalid input parameters")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountInactive    = errors.New("user account is deactivated")
	slugSanitizer         = regexp.MustCompile(`[^a-z0-9-]+`)
)

// RegisterTenantInput merepresentasikan payload pendaftaran organisasi/toko baru.
type RegisterTenantInput struct {
	TenantName    string `json:"tenant_name"`
	TenantSlug    string `json:"tenant_slug"`
	BusinessType  string `json:"business_type"`
	OutletName    string `json:"outlet_name"`
	OutletAddress string `json:"outlet_address"`
	OwnerFullName string `json:"owner_full_name"`
	OwnerEmail    string `json:"owner_email"`
	OwnerPassword string `json:"owner_password"`
}

// RegisterTenantOutput merepresentasikan hasil pendaftaran organisasi beserta akun Owner.
type RegisterTenantOutput struct {
	Tenant domain.Tenant `json:"tenant"`
	Outlet domain.Outlet `json:"outlet"`
	Owner  domain.User   `json:"owner"`
}

// LoginInput merepresentasikan kredensial masuk pengguna.
type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginOutput merepresentasikan respons sukses login beserta pasangan Dual-Token JWT.
type LoginOutput struct {
	User   domain.User      `json:"user"`
	Tokens domain.TokenPair `json:"tokens"`
}

// AuthService mengelola alur bisnis autentikasi, tenant, sesi Redis, dan RBAC.
type AuthService struct {
	cfg      config.Config
	repo     repository.AuthRepository
	sessions repository.SessionStore
}

// NewAuthService membuat instance AuthService baru.
func NewAuthService(cfg config.Config, repo repository.AuthRepository, sessions repository.SessionStore) *AuthService {
	return &AuthService{
		cfg:      cfg,
		repo:     repo,
		sessions: sessions,
	}
}

// RegisterTenant mendaftarkan organisasi baru, cabang utama, dan akun Owner.
func (s *AuthService) RegisterTenant(ctx context.Context, in RegisterTenantInput) (*RegisterTenantOutput, error) {
	tenantName := strings.TrimSpace(in.TenantName)
	ownerEmail := strings.ToLower(strings.TrimSpace(in.OwnerEmail))
	ownerName := strings.TrimSpace(in.OwnerFullName)

	if tenantName == "" || ownerEmail == "" || ownerName == "" || !strings.Contains(ownerEmail, "@") {
		return nil, ErrInvalidInput
	}

	hash, err := security.HashPassword(in.OwnerPassword)
	if err != nil {
		return nil, err
	}

	slug := normalizeSlug(in.TenantSlug, tenantName)
	bType := strings.ToUpper(strings.TrimSpace(in.BusinessType))
	if bType == "" {
		bType = "FNB"
	}

	outletName := strings.TrimSpace(in.OutletName)
	if outletName == "" {
		outletName = tenantName + " - Pusat"
	}

	now := time.Now().UTC()
	tenantID := newID("tnt")
	outletID := newID("out")
	ownerID := newID("usr")

	tenant := domain.Tenant{
		ID:               tenantID,
		Name:             tenantName,
		Slug:             slug,
		BusinessType:     bType,
		SubscriptionPlan: "PRO",
		IsActive:         true,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	outlet := domain.Outlet{
		ID:        outletID,
		TenantID:  tenantID,
		Code:      "MAIN-01",
		Name:      outletName,
		Address:   strings.TrimSpace(in.OutletAddress),
		Timezone:  "Asia/Jakarta",
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	owner := domain.User{
		ID:              ownerID,
		TenantID:        tenantID,
		DefaultOutletID: outletID,
		Role:            domain.RoleOwner,
		Permissions:     domain.DefaultRolePermissions[domain.RoleOwner],
		FullName:        ownerName,
		Email:           ownerEmail,
		PasswordHash:    hash,
		IsActive:        true,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.repo.CreateTenantWithOwner(ctx, tenant, outlet, owner); err != nil {
		return nil, err
	}

	return &RegisterTenantOutput{
		Tenant: tenant,
		Outlet: outlet,
		Owner:  owner,
	}, nil
}

// Login memverifikasi email & password pengguna serta menerbitkan pasangan Dual-Token JWT.
func (s *AuthService) Login(ctx context.Context, in LoginInput) (*LoginOutput, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email == "" || in.Password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	if !user.IsActive {
		return nil, ErrAccountInactive
	}

	matched, err := security.VerifyPassword(in.Password, user.PasswordHash)
	if err != nil || !matched {
		return nil, ErrInvalidCredentials
	}

	now := time.Now().UTC()
	_ = s.repo.UpdateLastLogin(ctx, user.ID, now)
	user.LastLoginAt = &now

	tokens, err := s.issueDualTokens(ctx, *user, now)
	if err != nil {
		return nil, err
	}

	return &LoginOutput{
		User:   *user,
		Tokens: *tokens,
	}, nil
}

func (s *AuthService) issueDualTokens(ctx context.Context, user domain.User, now time.Time) (*domain.TokenPair, error) {
	jti := newID("jti")
	sid := newID("sid")

	accessExp := now.Add(s.cfg.AccessTokenTTL)
	refreshExp := now.Add(s.cfg.RefreshTokenTTL)

	accessClaims := security.AccessTokenClaims{
		JTI:         jti,
		Sub:         user.ID,
		TenantID:    user.TenantID,
		OutletID:    user.DefaultOutletID,
		Role:        string(user.Role),
		Permissions: user.Permissions,
		Iat:         now.Unix(),
		Exp:         accessExp.Unix(),
	}

	refreshClaims := security.RefreshTokenClaims{
		SID:      sid,
		Sub:      user.ID,
		TenantID: user.TenantID,
		Iat:      now.Unix(),
		Exp:      refreshExp.Unix(),
	}

	accessToken, err := security.SignToken(accessClaims, s.cfg.JWTAccessSecret)
	if err != nil {
		return nil, err
	}

	refreshToken, err := security.SignToken(refreshClaims, s.cfg.JWTRefreshSecret)
	if err != nil {
		return nil, err
	}

	if err := s.sessions.SaveRefreshSession(ctx, repository.RefreshSession{
		SessionID: sid,
		UserID:    user.ID,
		TenantID:  user.TenantID,
		ExpiresAt: refreshExp,
		CreatedAt: now,
	}); err != nil {
		return nil, err
	}

	return &domain.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.cfg.AccessTokenTTL.Seconds()),
	}, nil
}

func normalizeSlug(slug, fallbackName string) string {
	raw := strings.ToLower(strings.TrimSpace(slug))
	if raw == "" {
		raw = strings.ToLower(strings.TrimSpace(fallbackName))
	}
	raw = strings.ReplaceAll(raw, " ", "-")
	raw = slugSanitizer.ReplaceAllString(raw, "")
	raw = strings.Trim(raw, "-")
	if raw == "" {
		return "tenant-" + newID("slug")
	}
	return raw
}

func newID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return prefix + "-" + hex.EncodeToString(b)
}
