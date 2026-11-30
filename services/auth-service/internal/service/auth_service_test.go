package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Ericko9/OmniFlow/services/auth-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/domain"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/repository"
)

func newTestAuthService() *AuthService {
	cfg := config.Config{
		ServiceName:      "auth-service-test",
		Environment:      "test",
		JWTAccessSecret:  "test-access-secret-key-omniflow-32b",
		JWTRefreshSecret: "test-refresh-secret-key-omniflow-32b",
		AccessTokenTTL:   15 * time.Minute,
		RefreshTokenTTL:  24 * time.Hour,
	}
	repo := repository.NewMemoryAuthRepository()
	sessions := repository.NewMemorySessionStore()
	return NewAuthService(cfg, repo, sessions)
}

func TestRegisterLoginRefreshAndLogoutLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := newTestAuthService()

	// 1. Register Tenant & Owner
	regOut, err := svc.RegisterTenant(ctx, RegisterTenantInput{
		TenantName:    "Kopi Senja Nusantara",
		TenantSlug:    "kopi-senja",
		BusinessType:  "FNB",
		OutletName:    "Cabang Dago Bandung",
		OutletAddress: "Jl. Ir. H. Juanda No. 10, Bandung",
		OwnerFullName: "Ericko Wicaksono",
		OwnerEmail:    "owner@kopisenja.id",
		OwnerPassword: "StrongPassword123!",
	})
	if err != nil {
		t.Fatalf("RegisterTenant failed: %v", err)
	}
	if regOut.Tenant.Slug != "kopi-senja" || regOut.Owner.Role != domain.RoleOwner {
		t.Fatalf("unexpected registration output: %+v", regOut)
	}

	// 2. Login dengan kredensial Owner
	loginOut, err := svc.Login(ctx, LoginInput{
		Email:    "owner@kopisenja.id",
		Password: "StrongPassword123!",
	})
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if loginOut.Tokens.AccessToken == "" || loginOut.Tokens.RefreshToken == "" {
		t.Fatal("expected non-empty access and refresh tokens")
	}

	// 3. Validasi Access Token
	claims, err := svc.ValidateAccessToken(ctx, loginOut.Tokens.AccessToken)
	if err != nil {
		t.Fatalf("ValidateAccessToken failed: %v", err)
	}
	if claims.TenantID != regOut.Tenant.ID || claims.Role != string(domain.RoleOwner) {
		t.Errorf("unexpected token claims: %+v", claims)
	}

	// 4. Refresh Token Rotation (One-Time Use)
	oldRefresh := loginOut.Tokens.RefreshToken
	rotatedPair, err := svc.RefreshToken(ctx, oldRefresh)
	if err != nil {
		t.Fatalf("RefreshToken rotation failed: %v", err)
	}

	// Percobaan pakai ulang Refresh Token lama harus ditolak (Replay Attack Protection)
	if _, err := svc.RefreshToken(ctx, oldRefresh); !errors.Is(err, ErrSessionRevoked) {
		t.Fatalf("expected ErrSessionRevoked on reused refresh token, got: %v", err)
	}

	// 5. Logout -> Access Token baru masuk blacklist JTI
	if err := svc.Logout(ctx, rotatedPair.AccessToken, rotatedPair.RefreshToken); err != nil {
		t.Fatalf("Logout failed: %v", err)
	}

	if _, err := svc.ValidateAccessToken(ctx, rotatedPair.AccessToken); !errors.Is(err, ErrSessionRevoked) {
		t.Fatalf("expected blacklisted access token to fail with ErrSessionRevoked, got: %v", err)
	}
}
