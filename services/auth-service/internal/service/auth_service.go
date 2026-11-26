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
	ErrInvalidInput = errors.New("invalid registration input")
	slugSanitizer   = regexp.MustCompile(`[^a-z0-9-]+`)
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

// AuthService mengelola alur bisnis autentikasi, tenant, dan RBAC.
type AuthService struct {
	cfg  config.Config
	repo repository.AuthRepository
}

// NewAuthService membuat instance AuthService baru.
func NewAuthService(cfg config.Config, repo repository.AuthRepository) *AuthService {
	return &AuthService{
		cfg:  cfg,
		repo: repo,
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
