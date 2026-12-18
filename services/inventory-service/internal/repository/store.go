// Package repository menyediakan penyimpanan data thread-safe untuk Katalog Produk dan Stok Multi-Outlet.
package repository

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/domain"
)

var (
	ErrCategoryNotFound  = errors.New("category not found")
	ErrDuplicateCategory = errors.New("category slug already exists for this tenant")
	ErrProductNotFound   = errors.New("product not found")
	ErrDuplicateSKU      = errors.New("product SKU already exists for this tenant")
	ErrInsufficientStock    = errors.New("insufficient available stock in outlet")
	ErrTransferNotFound     = errors.New("stock transfer document not found")
	ErrReservationNotFound  = errors.New("stock reservation not found")
	ErrDuplicateReservation = errors.New("stock reservation for this order already exists")
)

// InventoryRepository mendefinisikan operasi penyimpanan katalog dan inventaris.
type InventoryRepository interface {
	CreateCategory(ctx context.Context, cat domain.Category) error
	GetCategoryByID(ctx context.Context, tenantID, categoryID string) (*domain.Category, error)
	ListCategories(ctx context.Context, tenantID string) ([]domain.Category, error)

	CreateProduct(ctx context.Context, prod domain.Product) error
	UpdateProduct(ctx context.Context, prod domain.Product) error
	GetProductByID(ctx context.Context, tenantID, productID string) (*domain.Product, error)
	FindProductBySKUOrBarcode(ctx context.Context, tenantID, code string) (*domain.Product, error)
	ListProducts(ctx context.Context, tenantID, categoryID string) ([]domain.Product, error)
}

// MemoryInventoryRepository mengimplementasikan InventoryRepository di memori dengan RWMutex.
type MemoryInventoryRepository struct {
	mu                sync.RWMutex
	categories        map[string]domain.Category
	products          map[string]domain.Product
	stocks            map[string]domain.OutletStock // key: tenantID + ":" + outletID + ":" + productID
	movements         []domain.StockMovement
	transfers         map[string]domain.StockTransfer
	reservations      map[string]domain.StockReservation
	orderReservations map[string]string
}

// NewMemoryInventoryRepository membuat instance baru penyimpanan inventaris.
func NewMemoryInventoryRepository() *MemoryInventoryRepository {
	return &MemoryInventoryRepository{
		categories:        make(map[string]domain.Category),
		products:          make(map[string]domain.Product),
		stocks:            make(map[string]domain.OutletStock),
		movements:         make([]domain.StockMovement, 0, 64),
		transfers:         make(map[string]domain.StockTransfer),
		reservations:      make(map[string]domain.StockReservation),
		orderReservations: make(map[string]string),
	}
}

func (r *MemoryInventoryRepository) CreateCategory(_ context.Context, cat domain.Category) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existing := range r.categories {
		if existing.TenantID == cat.TenantID && strings.EqualFold(existing.Slug, cat.Slug) {
			return ErrDuplicateCategory
		}
	}
	r.categories[cat.ID] = cat
	return nil
}

func (r *MemoryInventoryRepository) GetCategoryByID(_ context.Context, tenantID, categoryID string) (*domain.Category, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	c, ok := r.categories[categoryID]
	if !ok || c.TenantID != tenantID {
		return nil, ErrCategoryNotFound
	}
	copied := c
	return &copied, nil
}

func (r *MemoryInventoryRepository) ListCategories(_ context.Context, tenantID string) ([]domain.Category, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]domain.Category, 0)
	for _, c := range r.categories {
		if c.TenantID == tenantID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (r *MemoryInventoryRepository) CreateProduct(_ context.Context, prod domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existing := range r.products {
		if existing.TenantID == prod.TenantID && strings.EqualFold(existing.SKU, prod.SKU) {
			return ErrDuplicateSKU
		}
	}
	r.products[prod.ID] = prod
	return nil
}

func (r *MemoryInventoryRepository) UpdateProduct(_ context.Context, prod domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, ok := r.products[prod.ID]
	if !ok || existing.TenantID != prod.TenantID {
		return ErrProductNotFound
	}
	r.products[prod.ID] = prod
	return nil
}

func (r *MemoryInventoryRepository) GetProductByID(_ context.Context, tenantID, productID string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.products[productID]
	if !ok || p.TenantID != tenantID {
		return nil, ErrProductNotFound
	}
	copied := p
	return &copied, nil
}

func (r *MemoryInventoryRepository) FindProductBySKUOrBarcode(_ context.Context, tenantID, code string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	clean := strings.TrimSpace(code)
	for _, p := range r.products {
		if p.TenantID == tenantID && (strings.EqualFold(p.SKU, clean) || (p.Barcode != "" && strings.EqualFold(p.Barcode, clean))) {
			copied := p
			return &copied, nil
		}
	}
	return nil, ErrProductNotFound
}

func (r *MemoryInventoryRepository) ListProducts(_ context.Context, tenantID, categoryID string) ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]domain.Product, 0)
	for _, p := range r.products {
		if p.TenantID != tenantID {
			continue
		}
		if categoryID != "" && p.CategoryID != categoryID {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}
