-- =============================================================================
-- Migration: 000002_multi_outlet_stock_and_warehouse.up.sql
-- Service  : inventory-service (Multi-Outlet Stock, Ledger & Inter-Outlet Transfer)
-- =============================================================================

CREATE TABLE IF NOT EXISTS outlet_stocks (
    id                  VARCHAR(64) PRIMARY KEY,
    tenant_id           VARCHAR(64) NOT NULL,
    outlet_id           VARCHAR(64) NOT NULL,
    product_id          VARCHAR(64) NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    quantity_on_hand    INT NOT NULL DEFAULT 0 CHECK (quantity_on_hand >= 0),
    quantity_reserved   INT NOT NULL DEFAULT 0 CHECK (quantity_reserved >= 0),
    low_stock_threshold INT NOT NULL DEFAULT 10,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, outlet_id, product_id)
);

CREATE INDEX IF NOT EXISTS idx_outlet_stocks_lookup ON outlet_stocks(tenant_id, outlet_id);

CREATE TABLE IF NOT EXISTS stock_movements (
    id                   VARCHAR(64) PRIMARY KEY,
    tenant_id            VARCHAR(64) NOT NULL,
    outlet_id            VARCHAR(64) NOT NULL,
    product_id           VARCHAR(64) NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    movement_type        VARCHAR(32) NOT NULL,
    quantity_delta       INT NOT NULL,
    balance_before       INT NOT NULL,
    balance_after        INT NOT NULL,
    reference_no         VARCHAR(80) NOT NULL DEFAULT '',
    notes                TEXT NOT NULL DEFAULT '',
    performed_by_user_id VARCHAR(64) NOT NULL DEFAULT '',
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_stock_movements_outlet_time ON stock_movements(tenant_id, outlet_id, created_at DESC);

CREATE TABLE IF NOT EXISTS stock_transfers (
    id                    VARCHAR(64) PRIMARY KEY,
    transfer_number       VARCHAR(64) NOT NULL,
    tenant_id             VARCHAR(64) NOT NULL,
    source_outlet_id      VARCHAR(64) NOT NULL,
    destination_outlet_id VARCHAR(64) NOT NULL,
    status                VARCHAR(24) NOT NULL DEFAULT 'DRAFT',
    notes                 TEXT NOT NULL DEFAULT '',
    created_by_user_id    VARCHAR(64) NOT NULL DEFAULT '',
    dispatched_at         TIMESTAMPTZ,
    received_at           TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, transfer_number)
);

CREATE TABLE IF NOT EXISTS stock_transfer_items (
    id          VARCHAR(64) PRIMARY KEY,
    transfer_id VARCHAR(64) NOT NULL REFERENCES stock_transfers(id) ON DELETE CASCADE,
    product_id  VARCHAR(64) NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    sku         VARCHAR(64) NOT NULL,
    quantity    INT NOT NULL CHECK (quantity > 0)
);
