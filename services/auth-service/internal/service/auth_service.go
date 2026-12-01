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

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/domain"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/events"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/repository"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/security"
)

var (
	ErrInvalidInput       = errors.New("invalid input parameters")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountInactive    = errors.New("user account is deactivated")
	ErrSessionRevoked     = errors.New("token has been revoked or rotated")
	ErrInvalidRole        = errors.New("unsupported RBAC role code")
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

// RefreshTokenInput merepresentasikan request untuk merotasi Refresh Token.
type RefreshTokenInput struct {
	RefreshToken string `json:"refresh_token"`
}

// LogoutInput merepresentasikan request untuk mencabut sesi login aktif.
type LogoutInput struct {
	RefreshToken string `json:"refresh_token,omitempty"`
}

// CreateStaffInput merepresentasikan request pembuatan akun staf baru dalam satu tenant.
type CreateStaffInput struct {
	FullName        string          `json:"full_name"`
	Email           string          `json:"email"`
	Password        string          `json:"password"`
	Role            domain.RoleCode `json:"role"`
	DefaultOutletID string          `json:"default_outlet_id,omitempty"`
}

// ProfileOutput merepresentasikan detail profil user beserta organisasi dan cabang utamanya.
type ProfileOutput struct {
	User   domain.User    `json:"user"`
	Tenant domain.Tenant  `json:"tenant"`
	Outlet *domain.Outlet `json:"outlet,omitempty"`
}

// AuthService mengelola alur bisnis autentikasi, tenant, sesi Redis, RBAC, dan publikasi event domain.
type AuthService struct {
	cfg       config.Config
	repo      repository.AuthRepository
	sessions  repository.SessionStore
	publisher events.EventPublisher
}

// NewAuthService membuat instance AuthService baru dengan default BrokerEventPublisher.
func NewAuthService(cfg config.Config, repo repository.AuthRepository, sessions repository.SessionStore) *AuthService {
	return &AuthService{
		cfg:       cfg,
		repo:      repo,
		sessions:  sessions,
		publisher: events.NewBrokerEventPublisher(cfg.RabbitMQURL),
	}
}

// WithEventPublisher menyuntikkan custom EventPublisher (mis. untuk observabilitas atau pengujian).
func (s *AuthService) WithEventPublisher(pub events.EventPublisher) *AuthService {
	if pub != nil {
		s.publisher = pub
	}
	return s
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

	if s.publisher != nil {
		_ = s.publisher.PublishTenantCreated(ctx, commondto.TenantCreatedPayload{
			TenantID:         tenant.ID,
			TenantName:       tenant.Name,
			TenantSlug:       tenant.Slug,
			BusinessType:     tenant.BusinessType,
			SubscriptionPlan: tenant.SubscriptionPlan,
			DefaultOutletID:  outlet.ID,
			OwnerUserID:      owner.ID,
			OwnerEmail:       owner.Email,
			CreatedAt:        now,
		})
		_ = s.publisher.PublishUserRegistered(ctx, commondto.UserRegisteredPayload{
			UserID:          owner.ID,
			TenantID:        tenant.ID,
			DefaultOutletID: outlet.ID,
			FullName:        owner.FullName,
			Email:           owner.Email,
			Role:            string(owner.Role),
			RegisteredAt:    now,
		})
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

// RefreshToken memvalidasi Refresh Token, menghapus sesi lama (One-Time Rotation),
// dan menerbitkan pasangan Access Token + Refresh Token baru.
func (s *AuthService) RefreshToken(ctx context.Context, refreshTokenStr string) (*domain.TokenPair, error) {
	now := time.Now().UTC()
	claims, err := security.VerifyRefreshToken(strings.TrimSpace(refreshTokenStr), s.cfg.JWTRefreshSecret, now)
	if err != nil {
		return nil, ErrSessionRevoked
	}

	sess, err := s.sessions.GetRefreshSession(ctx, claims.SID)
	if err != nil || sess.UserID != claims.Sub {
		return nil, ErrSessionRevoked
	}

	// Rotasi satu kali pakai: hapus sesi refresh lama agar tidak bisa dipakai ulang (replay attack protection)
	_ = s.sessions.DeleteRefreshSession(ctx, claims.SID)

	user, err := s.repo.GetUserByID(ctx, claims.Sub)
	if err != nil {
		return nil, ErrSessionRevoked
	}
	if !user.IsActive {
		return nil, ErrAccountInactive
	}

	return s.issueDualTokens(ctx, *user, now)
}

// Logout mem-blacklist Access Token JTI saat ini dan mencabut sesi Refresh Token di Redis.
func (s *AuthService) Logout(ctx context.Context, accessTokenStr, refreshTokenStr string) error {
	now := time.Now().UTC()

	if trimmedAccess := strings.TrimSpace(accessTokenStr); trimmedAccess != "" {
		if claims, err := security.VerifyAccessToken(trimmedAccess, s.cfg.JWTAccessSecret, now); err == nil {
			_ = s.sessions.BlacklistAccessToken(ctx, claims.JTI, time.Unix(claims.Exp, 0).UTC())
		}
	}

	if trimmedRefresh := strings.TrimSpace(refreshTokenStr); trimmedRefresh != "" {
		if claims, err := security.VerifyRefreshToken(trimmedRefresh, s.cfg.JWTRefreshSecret, now); err == nil {
			_ = s.sessions.DeleteRefreshSession(ctx, claims.SID)
		}
	}

	return nil
}

// ValidateAccessToken memverifikasi signature Access Token sekaligus mengecek status blacklist JTI.
func (s *AuthService) ValidateAccessToken(ctx context.Context, accessTokenStr string) (*security.AccessTokenClaims, error) {
	claims, err := security.VerifyAccessToken(strings.TrimSpace(accessTokenStr), s.cfg.JWTAccessSecret, time.Now().UTC())
	if err != nil {
		return nil, err
	}

	blacklisted, err := s.sessions.IsAccessTokenBlacklisted(ctx, claims.JTI)
	if err != nil || blacklisted {
		return nil, ErrSessionRevoked
	}
	return claims, nil
}

// GetProfile mengambil data lengkap user, organisasi (tenant), dan outlet aktif.
func (s *AuthService) GetProfile(ctx context.Context, userID string) (*ProfileOutput, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	tenant, err := s.repo.GetTenantByID(ctx, user.TenantID)
	if err != nil {
		return nil, err
	}

	var outlet *domain.Outlet
	if user.DefaultOutletID != "" {
		if o, err := s.repo.GetOutletByID(ctx, user.DefaultOutletID); err == nil {
			outlet = o
		}
	}

	return &ProfileOutput{
		User:   *user,
		Tenant: *tenant,
		Outlet: outlet,
	}, nil
}

// CreateStaffUser menambahkan akun staf baru (Cashier, Manager, Warehouse, Admin) ke dalam Tenant aktif.
func (s *AuthService) CreateStaffUser(ctx context.Context, tenantID string, in CreateStaffInput) (*domain.User, error) {
	fullName := strings.TrimSpace(in.FullName)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if fullName == "" || email == "" || !strings.Contains(email, "@") {
		return nil, ErrInvalidInput
	}

	perms, validRole := domain.DefaultRolePermissions[in.Role]
	if !validRole {
		return nil, ErrInvalidRole
	}

	hash, err := security.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	staff := domain.User{
		ID:              newID("usr"),
		TenantID:        tenantID,
		DefaultOutletID: strings.TrimSpace(in.DefaultOutletID),
		Role:            in.Role,
		Permissions:     perms,
		FullName:        fullName,
		Email:           email,
		PasswordHash:    hash,
		IsActive:        true,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.repo.CreateUser(ctx, staff); err != nil {
		return nil, err
	}

	if s.publisher != nil {
		_ = s.publisher.PublishUserRegistered(ctx, commondto.UserRegisteredPayload{
			UserID:          staff.ID,
			TenantID:        staff.TenantID,
			DefaultOutletID: staff.DefaultOutletID,
			FullName:        staff.FullName,
			Email:           staff.Email,
			Role:            string(staff.Role),
			RegisteredAt:    now,
		})
	}

	return &staff, nil
}

// ListTenantUsers mengembalikan seluruh staf yang terdaftar pada sebuah tenant.
func (s *AuthService) ListTenantUsers(ctx context.Context, tenantID string) ([]domain.User, error) {
	return s.repo.ListUsersByTenant(ctx, tenantID)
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
