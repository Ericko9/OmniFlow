-- =============================================================================
-- OmniFlow Auth Service: Multi-Tenant Organization, Outlet, User & RBAC Schema
-- Database: omniflow_auth
-- =============================================================================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- 1. Tenants (Organizations / Brands)
CREATE TABLE IF NOT EXISTS tenants (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(150) NOT NULL,
    slug VARCHAR(100) NOT NULL UNIQUE,
    business_type VARCHAR(50) NOT NULL DEFAULT 'RETAIL', -- RETAIL, FNB, SERVICE
    subscription_plan VARCHAR(50) NOT NULL DEFAULT 'PRO',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Outlets (Store Branches per Tenant)
CREATE TABLE IF NOT EXISTS outlets (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    code VARCHAR(50) NOT NULL,
    name VARCHAR(150) NOT NULL,
    address TEXT,
    timezone VARCHAR(64) NOT NULL DEFAULT 'Asia/Jakarta',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, code)
);

CREATE INDEX idx_outlets_tenant_id ON outlets(tenant_id);

-- 3. Roles (RBAC)
CREATE TABLE IF NOT EXISTS roles (
    code VARCHAR(50) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT
);

-- 4. Permissions
CREATE TABLE IF NOT EXISTS permissions (
    code VARCHAR(100) PRIMARY KEY,
    description TEXT NOT NULL
);

-- 5. Role-Permission Mapping
CREATE TABLE IF NOT EXISTS role_permissions (
    role_code VARCHAR(50) NOT NULL REFERENCES roles(code) ON DELETE CASCADE,
    permission_code VARCHAR(100) NOT NULL REFERENCES permissions(code) ON DELETE CASCADE,
    PRIMARY KEY (role_code, permission_code)
);

-- 6. Users (Multi-Tenant Staff, Managers, Cashiers, Owners)
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    default_outlet_id UUID REFERENCES outlets(id) ON DELETE SET NULL,
    role_code VARCHAR(50) NOT NULL REFERENCES roles(code),
    full_name VARCHAR(150) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_tenant_id ON users(tenant_id);
CREATE INDEX idx_users_email ON users(email);

-- Seed Default System Roles & Permissions
INSERT INTO roles (code, name, description) VALUES
    ('OWNER', 'Organization Owner', 'Full administrative access across all tenant outlets and billing'),
    ('ADMIN', 'System Administrator', 'Manage outlets, users, catalog, inventory, and financial reports'),
    ('MANAGER', 'Outlet Manager', 'Manage outlet stock adjustments, shift reports, and void orders'),
    ('CASHIER', 'POS Cashier', 'Execute POS checkout, payments, and view product catalog'),
    ('WAREHOUSE', 'Warehouse Staff', 'Manage stock-in PO, stock transfers, and inventory audits')
ON CONFLICT (code) DO NOTHING;

INSERT INTO permissions (code, description) VALUES
    ('tenant:manage', 'Update tenant settings and subscription'),
    ('outlets:manage', 'Create and update store outlets'),
    ('users:read', 'View staff and user profiles'),
    ('users:write', 'Create, update, or deactivate staff accounts'),
    ('inventory:read', 'View product catalog and stock levels'),
    ('inventory:write', 'Create products, stock-in, and stock transfers'),
    ('orders:read', 'View POS orders and transaction history'),
    ('orders:write', 'Create POS checkout orders and process payments'),
    ('analytics:read', 'View sales revenue and analytical reports')
ON CONFLICT (code) DO NOTHING;
