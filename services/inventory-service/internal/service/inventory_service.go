// Package service mengimplementasikan aturan bisnis Katalog Produk dan Manajemen Stok Multi-Outlet.
package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/domain"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/lock"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/repository"
)

var (
	ErrInvalidInput  = errors.New("invalid inventory input parameters")
	ErrNegativePrice = errors.New("cost_price and selling_price must be non-negative")
	slugRegex        = regexp.MustCompile(`[^a-z0-9-]+`)
)

// CreateCategoryInput merepresentasikan request pembuatan kategori produk.
type CreateCategoryInput struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

// CreateProductInput merepresentasikan request pembuatan produk master baru.
type CreateProductInput struct {
	CategoryID     string  `json:"category_id"`
	UnitCode       string  `json:"unit_code"`
	SKU            string  `json:"sku"`
	Barcode        string  `json:"barcode"`
	Name           string  `json:"name"`
	Description    string  `json:"description"`
	ImageURL       string  `json:"image_url"`
	CostPrice      float64 `json:"cost_price"`
	SellingPrice   float64 `json:"selling_price"`
	TrackInventory *bool   `json:"track_inventory,omitempty"`
}

// UpdateProductInput merepresentasikan request pembaruan data produk master.
type UpdateProductInput struct {
	Name         string  `json:"name"`
	Barcode      string  `json:"barcode"`
	Description  string  `json:"description"`
	ImageURL     string  `json:"image_url"`
	CostPrice    float64 `json:"cost_price"`
	SellingPrice float64 `json:"selling_price"`
	IsActive     *bool   `json:"is_active,omitempty"`
}

// InventoryService mengelola logika bisnis katalog, mutasi stok, reservasi konkurensi, dan transfer antar outlet.
type InventoryService struct {
	cfg    config.Config
	repo   *repository.MemoryInventoryRepository
	locker lock.DistributedLocker
}

// NewInventoryService membuat instance InventoryService baru dengan RedlockManager default.
func NewInventoryService(cfg config.Config, repo *repository.MemoryInventoryRepository) *InventoryService {
	return &InventoryService{
		cfg:    cfg,
		repo:   repo,
		locker: lock.NewRedlockManager(),
	}
}

// WithLockManager menyuntikkan custom DistributedLocker untuk keperluan klaster atau pengujian.
func (s *InventoryService) WithLockManager(locker lock.DistributedLocker) *InventoryService {
	if locker != nil {
		s.locker = locker
	}
	return s
}

// CreateCategory menambahkan kategori produk baru untuk tenant aktif.
func (s *InventoryService) CreateCategory(ctx context.Context, tenantID string, in CreateCategoryInput) (*domain.Category, error) {
	name := strings.TrimSpace(in.Name)
	if tenantID == "" || name == "" {
		return nil, ErrInvalidInput
	}

	now := time.Now().UTC()
	cat := domain.Category{
		ID:          newID("cat"),
		TenantID:    tenantID,
		Name:        name,
		Slug:        sanitizeSlug(in.Slug, name),
		Description: strings.TrimSpace(in.Description),
		IsActive:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateCategory(ctx, cat); err != nil {
		return nil, err
	}
	return &cat, nil
}

// ListCategories mengembalikan seluruh kategori milik tenant aktif.
func (s *InventoryService) ListCategories(ctx context.Context, tenantID string) ([]domain.Category, error) {
	return s.repo.ListCategories(ctx, tenantID)
}

// CreateProduct menambahkan produk master baru beserta dukungan SKU dan Barcode.
func (s *InventoryService) CreateProduct(ctx context.Context, tenantID string, in CreateProductInput) (*domain.Product, error) {
	name := strings.TrimSpace(in.Name)
	sku := strings.ToUpper(strings.TrimSpace(in.SKU))
	catID := strings.TrimSpace(in.CategoryID)

	if tenantID == "" || name == "" || sku == "" || catID == "" {
		return nil, ErrInvalidInput
	}
	if in.CostPrice < 0 || in.SellingPrice < 0 {
		return nil, ErrNegativePrice
	}

	if _, err := s.repo.GetCategoryByID(ctx, tenantID, catID); err != nil {
		return nil, err
	}

	unitCode := strings.ToUpper(strings.TrimSpace(in.UnitCode))
	if unitCode == "" {
		unitCode = "PCS"
	}

	trackInv := true
	if in.TrackInventory != nil {
		trackInv = *in.TrackInventory
	}

	now := time.Now().UTC()
	prod := domain.Product{
		ID:             newID("prd"),
		TenantID:       tenantID,
		CategoryID:     catID,
		UnitCode:       unitCode,
		SKU:            sku,
		Barcode:        strings.TrimSpace(in.Barcode),
		Name:           name,
		Description:    strings.TrimSpace(in.Description),
		ImageURL:       strings.TrimSpace(in.ImageURL),
		CostPrice:      in.CostPrice,
		SellingPrice:   in.SellingPrice,
		TrackInventory: trackInv,
		IsActive:       true,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.repo.CreateProduct(ctx, prod); err != nil {
		return nil, err
	}
	return &prod, nil
}

// UpdateProduct memperbarui informasi produk master (harga, barcode, gambar, status aktif).
func (s *InventoryService) UpdateProduct(ctx context.Context, tenantID, productID string, in UpdateProductInput) (*domain.Product, error) {
	prod, err := s.repo.GetProductByID(ctx, tenantID, productID)
	if err != nil {
		return nil, err
	}
	if in.CostPrice < 0 || in.SellingPrice < 0 {
		return nil, ErrNegativePrice
	}

	if trimmed := strings.TrimSpace(in.Name); trimmed != "" {
		prod.Name = trimmed
	}
	if trimmed := strings.TrimSpace(in.Barcode); trimmed != "" {
		prod.Barcode = trimmed
	}
	if in.Description != "" {
		prod.Description = strings.TrimSpace(in.Description)
	}
	if in.ImageURL != "" {
		prod.ImageURL = strings.TrimSpace(in.ImageURL)
	}
	if in.CostPrice > 0 {
		prod.CostPrice = in.CostPrice
	}
	if in.SellingPrice > 0 {
		prod.SellingPrice = in.SellingPrice
	}
	if in.IsActive != nil {
		prod.IsActive = *in.IsActive
	}
	prod.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateProduct(ctx, *prod); err != nil {
		return nil, err
	}
	return prod, nil
}

// LookupProductByCode mencari produk berdasarkan SKU atau scan Barcode kasir POS.
func (s *InventoryService) LookupProductByCode(ctx context.Context, tenantID, code string) (*domain.Product, error) {
	return s.repo.FindProductBySKUOrBarcode(ctx, tenantID, code)
}

// ListProducts mengembalikan daftar produk master dalam satu tenant.
func (s *InventoryService) ListProducts(ctx context.Context, tenantID, categoryID string) ([]domain.Product, error) {
	return s.repo.ListProducts(ctx, tenantID, categoryID)
}

func sanitizeSlug(slug, fallback string) string {
	raw := strings.ToLower(strings.TrimSpace(slug))
	if raw == "" {
		raw = strings.ToLower(strings.TrimSpace(fallback))
	}
	raw = strings.ReplaceAll(raw, " ", "-")
	raw = slugRegex.ReplaceAllString(raw, "")
	return strings.Trim(raw, "-")
}

func newID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return prefix + "-" + hex.EncodeToString(b)
}
