-- =============================================================================
-- Migration: 000001_init_catalog_schema.up.sql
-- Service  : inventory-service (Catalog: Units, Categories, Products, Variants)
-- =============================================================================

CREATE TABLE IF NOT EXISTS units (
    id               VARCHAR(64) PRIMARY KEY,
    tenant_id        VARCHAR(64) NOT NULL,
    code             VARCHAR(24) NOT NULL,
    name             VARCHAR(64) NOT NULL,
    precision_digits INT NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, code)
);

CREATE TABLE IF NOT EXISTS categories (
    id          VARCHAR(64) PRIMARY KEY,
    tenant_id   VARCHAR(64) NOT NULL,
    name        VARCHAR(120) NOT NULL,
    slug        VARCHAR(140) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, slug)
);

CREATE TABLE IF NOT EXISTS products (
    id              VARCHAR(64) PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    category_id     VARCHAR(64) NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    unit_code       VARCHAR(24) NOT NULL DEFAULT 'PCS',
    sku             VARCHAR(64) NOT NULL,
    barcode         VARCHAR(64) NOT NULL DEFAULT '',
    name            VARCHAR(180) NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    image_url       TEXT NOT NULL DEFAULT '',
    cost_price      NUMERIC(14, 2) NOT NULL DEFAULT 0,
    selling_price   NUMERIC(14, 2) NOT NULL DEFAULT 0,
    track_inventory BOOLEAN NOT NULL DEFAULT TRUE,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, sku)
);

CREATE INDEX IF NOT EXISTS idx_products_tenant_barcode ON products(tenant_id, barcode);
CREATE INDEX IF NOT EXISTS idx_products_tenant_category ON products(tenant_id, category_id);

CREATE TABLE IF NOT EXISTS product_variants (
    id               VARCHAR(64) PRIMARY KEY,
    tenant_id        VARCHAR(64) NOT NULL,
    product_id       VARCHAR(64) NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    sku              VARCHAR(64) NOT NULL,
    barcode          VARCHAR(64) NOT NULL DEFAULT '',
    variant_name     VARCHAR(120) NOT NULL,
    attributes_json  JSONB NOT NULL DEFAULT '{}'::jsonb,
    additional_price NUMERIC(14, 2) NOT NULL DEFAULT 0,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, sku)
);
