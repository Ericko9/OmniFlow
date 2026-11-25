// Package domain mendefinisikan entitas inti Multi-Tenant, Outlet, User, dan RBAC.
package domain

import "time"

// RoleCode merepresentasikan peran standar pengguna dalam satu organisasi/tenant.
type RoleCode string

const (
	RoleOwner     RoleCode = "OWNER"
	RoleAdmin     RoleCode = "ADMIN"
	RoleManager   RoleCode = "MANAGER"
	RoleCashier   RoleCode = "CASHIER"
	RoleWarehouse RoleCode = "WAREHOUSE"
)

// DefaultRolePermissions memetakan setiap RoleCode ke daftar izin granularnya.
var DefaultRolePermissions = map[RoleCode][]string{
	RoleOwner: {
		"tenant:manage", "outlets:manage", "users:read", "users:write",
		"inventory:read", "inventory:write", "orders:read", "orders:write", "analytics:read",
	},
	RoleAdmin: {
		"outlets:manage", "users:read", "users:write",
		"inventory:read", "inventory:write", "orders:read", "orders:write", "analytics:read",
	},
	RoleManager: {
		"users:read", "inventory:read", "inventory:write",
		"orders:read", "orders:write", "analytics:read",
	},
	RoleCashier: {
		"inventory:read", "orders:read", "orders:write",
	},
	RoleWarehouse: {
		"inventory:read", "inventory:write",
	},
}

// Tenant merepresentasikan entitas perusahaan/organisasi di OmniFlow.
type Tenant struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	Slug             string    `json:"slug"`
	BusinessType     string    `json:"business_type"`
	SubscriptionPlan string    `json:"subscription_plan"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Outlet merepresentasikan cabang toko fisik atau gudang milik sebuah Tenant.
type Outlet struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	Timezone  string    `json:"timezone"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// User merepresentasikan akun pengguna (Owner, Admin, Manager, Kasir, Gudang).
type User struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenant_id"`
	DefaultOutletID string     `json:"default_outlet_id,omitempty"`
	Role            RoleCode   `json:"role"`
	Permissions     []string   `json:"permissions"`
	FullName        string     `json:"full_name"`
	Email           string     `json:"email"`
	PasswordHash    string     `json:"-"`
	IsActive        bool       `json:"is_active"`
	LastLoginAt     *time.Time `json:"last_login_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// TokenPair menyimpan pasangan Access Token dan Refresh Token hasil autentikasi.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}
