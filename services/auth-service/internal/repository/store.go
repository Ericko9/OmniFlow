// Package repository menyediakan abstraksi penyimpanan data untuk Tenant, Outlet, dan User.
package repository

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/Ericko9/OmniFlow/services/auth-service/internal/domain"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrDuplicateEmail     = errors.New("email is already registered")
	ErrDuplicateTenant    = errors.New("tenant slug is already registered")
	ErrTenantNotFound     = errors.New("tenant not found")
	ErrOutletNotFound     = errors.New("outlet not found")
)

// AuthRepository mendefinisikan kontrak persistensi untuk auth-service.
type AuthRepository interface {
	CreateTenantWithOwner(ctx context.Context, tenant domain.Tenant, outlet domain.Outlet, owner domain.User) error
	CreateUser(ctx context.Context, user domain.User) error
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	GetUserByID(ctx context.Context, id string) (*domain.User, error)
	GetTenantByID(ctx context.Context, id string) (*domain.Tenant, error)
	GetOutletByID(ctx context.Context, id string) (*domain.Outlet, error)
	UpdateLastLogin(ctx context.Context, userID string, loginTime time.Time) error
	ListUsersByTenant(ctx context.Context, tenantID string) ([]domain.User, error)
}

// MemoryAuthRepository adalah implementasi thread-safe dari AuthRepository.
type MemoryAuthRepository struct {
	mu          sync.RWMutex
	tenants     map[string]domain.Tenant
	tenantSlugs map[string]string
	outlets     map[string]domain.Outlet
	users       map[string]domain.User
	userEmails  map[string]string
}

// NewMemoryAuthRepository menginisialisasi instance MemoryAuthRepository.
func NewMemoryAuthRepository() *MemoryAuthRepository {
	return &MemoryAuthRepository{
		tenants:     make(map[string]domain.Tenant),
		tenantSlugs: make(map[string]string),
		outlets:     make(map[string]domain.Outlet),
		users:       make(map[string]domain.User),
		userEmails:  make(map[string]string),
	}
}

func (r *MemoryAuthRepository) CreateTenantWithOwner(_ context.Context, tenant domain.Tenant, outlet domain.Outlet, owner domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	slugKey := strings.ToLower(strings.TrimSpace(tenant.Slug))
	emailKey := strings.ToLower(strings.TrimSpace(owner.Email))

	if _, exists := r.tenantSlugs[slugKey]; exists {
		return ErrDuplicateTenant
	}
	if _, exists := r.userEmails[emailKey]; exists {
		return ErrDuplicateEmail
	}

	r.tenants[tenant.ID] = tenant
	r.tenantSlugs[slugKey] = tenant.ID
	r.outlets[outlet.ID] = outlet
	r.users[owner.ID] = owner
	r.userEmails[emailKey] = owner.ID
	return nil
}

func (r *MemoryAuthRepository) CreateUser(_ context.Context, user domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	emailKey := strings.ToLower(strings.TrimSpace(user.Email))
	if _, exists := r.userEmails[emailKey]; exists {
		return ErrDuplicateEmail
	}
	if _, exists := r.tenants[user.TenantID]; !exists {
		return ErrTenantNotFound
	}

	r.users[user.ID] = user
	r.userEmails[emailKey] = user.ID
	return nil
}

func (r *MemoryAuthRepository) GetUserByEmail(_ context.Context, email string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	emailKey := strings.ToLower(strings.TrimSpace(email))
	id, exists := r.userEmails[emailKey]
	if !exists {
		return nil, ErrUserNotFound
	}
	u := r.users[id]
	return &u, nil
}

func (r *MemoryAuthRepository) GetUserByID(_ context.Context, id string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	u, exists := r.users[id]
	if !exists {
		return nil, ErrUserNotFound
	}
	return &u, nil
}

func (r *MemoryAuthRepository) GetTenantByID(_ context.Context, id string) (*domain.Tenant, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, exists := r.tenants[id]
	if !exists {
		return nil, ErrTenantNotFound
	}
	return &t, nil
}

func (r *MemoryAuthRepository) GetOutletByID(_ context.Context, id string) (*domain.Outlet, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	o, exists := r.outlets[id]
	if !exists {
		return nil, ErrOutletNotFound
	}
	return &o, nil
}

func (r *MemoryAuthRepository) UpdateLastLogin(_ context.Context, userID string, loginTime time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	u, exists := r.users[userID]
	if !exists {
		return ErrUserNotFound
	}
	u.LastLoginAt = &loginTime
	u.UpdatedAt = loginTime
	r.users[userID] = u
	return nil
}

func (r *MemoryAuthRepository) ListUsersByTenant(_ context.Context, tenantID string) ([]domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var list []domain.User
	for _, u := range r.users {
		if u.TenantID == tenantID {
			list = append(list, u)
		}
	}
	return list, nil
}
