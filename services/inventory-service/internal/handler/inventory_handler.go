// Package handler menyediakan HTTP REST handler untuk inventory-service.
package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/repository"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/service"
)

// InventoryHandler menangani endpoint HTTP `/api/v1/inventory/*`.
type InventoryHandler struct {
	svc *service.InventoryService
}

// NewInventoryHandler membuat instance InventoryHandler baru.
func NewInventoryHandler(svc *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{svc: svc}
}

// RegisterRoutes mendaftarkan route katalog produk, stok multi-outlet, reservasi SAGA, dan OpenAPI ke http.ServeMux.
func (h *InventoryHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/inventory/openapi.yaml", h.HandleOpenAPISpec)
	mux.HandleFunc("GET /api/v1/inventory/docs", h.HandleSwaggerUI)
	mux.HandleFunc("POST /api/v1/inventory/categories", h.HandleCreateCategory)
	mux.HandleFunc("GET /api/v1/inventory/categories", h.HandleListCategories)
	mux.HandleFunc("POST /api/v1/inventory/products", h.HandleCreateProduct)
	mux.HandleFunc("GET /api/v1/inventory/products", h.HandleListOrLookupProducts)
	mux.HandleFunc("PUT /api/v1/inventory/products/{id}", h.HandleUpdateProduct)
	mux.HandleFunc("POST /api/v1/inventory/stocks/in", h.HandleStockIn)
	mux.HandleFunc("POST /api/v1/inventory/stocks/adjust", h.HandleStockAdjust)
	mux.HandleFunc("GET /api/v1/inventory/stocks", h.HandleListOutletStocks)
	mux.HandleFunc("GET /api/v1/inventory/stocks/movements", h.HandleListStockMovements)
	mux.HandleFunc("GET /api/v1/inventory/stocks/alerts", h.HandleListLowStockAlerts)
	mux.HandleFunc("POST /api/v1/inventory/transfers", h.HandleCreateTransfer)
	mux.HandleFunc("POST /api/v1/inventory/transfers/{id}/dispatch", h.HandleDispatchTransfer)
	mux.HandleFunc("POST /api/v1/inventory/transfers/{id}/receive", h.HandleReceiveTransfer)
	mux.HandleFunc("GET /api/v1/inventory/transfers", h.HandleListTransfers)
	mux.HandleFunc("POST /api/v1/inventory/reservations", h.HandleReserveStock)
	mux.HandleFunc("POST /api/v1/inventory/reservations/{id}/commit", h.HandleCommitReservation)
	mux.HandleFunc("POST /api/v1/inventory/reservations/{id}/release", h.HandleReleaseReservation)
}

func (h *InventoryHandler) HandleCreateCategory(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)

	var in service.CreateCategoryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		_ = commondto.WriteJSON(w, http.StatusBadRequest, commondto.NewErrorResponse(commondto.ErrCodeValidation, "Format JSON tidak valid", nil, reqID))
		return
	}

	cat, err := h.svc.CreateCategory(r.Context(), tenantID, in)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusCreated, commondto.NewSuccessResponse("Kategori berhasil dibuat", cat, reqID))
}

func (h *InventoryHandler) HandleListCategories(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)

	cats, err := h.svc.ListCategories(r.Context(), tenantID)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusOK, commondto.NewSuccessResponse("Daftar kategori berhasil dimuat", cats, reqID))
}

func (h *InventoryHandler) HandleCreateProduct(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)

	var in service.CreateProductInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		_ = commondto.WriteJSON(w, http.StatusBadRequest, commondto.NewErrorResponse(commondto.ErrCodeValidation, "Format JSON tidak valid", nil, reqID))
		return
	}

	prod, err := h.svc.CreateProduct(r.Context(), tenantID, in)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusCreated, commondto.NewSuccessResponse("Produk master berhasil ditambahkan", prod, reqID))
}

func (h *InventoryHandler) HandleListOrLookupProducts(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)

	if code := strings.TrimSpace(r.URL.Query().Get("code")); code != "" {
		prod, err := h.svc.LookupProductByCode(r.Context(), tenantID, code)
		if err != nil {
			writeDomainError(w, err, reqID)
			return
		}
		_ = commondto.WriteJSON(w, http.StatusOK, commondto.NewSuccessResponse("Produk ditemukan", prod, reqID))
		return
	}

	catID := strings.TrimSpace(r.URL.Query().Get("category_id"))
	prods, err := h.svc.ListProducts(r.Context(), tenantID, catID)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusOK, commondto.NewSuccessResponse("Daftar produk berhasil dimuat", prods, reqID))
}

func (h *InventoryHandler) HandleUpdateProduct(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)
	productID := r.PathValue("id")

	var in service.UpdateProductInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		_ = commondto.WriteJSON(w, http.StatusBadRequest, commondto.NewErrorResponse(commondto.ErrCodeValidation, "Format JSON tidak valid", nil, reqID))
		return
	}

	prod, err := h.svc.UpdateProduct(r.Context(), tenantID, productID, in)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusOK, commondto.NewSuccessResponse("Produk berhasil diperbarui", prod, reqID))
}

func (h *InventoryHandler) HandleStockIn(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)
	userID := strings.TrimSpace(r.Header.Get("X-User-ID"))

	var in service.StockInInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		_ = commondto.WriteJSON(w, http.StatusBadRequest, commondto.NewErrorResponse(commondto.ErrCodeValidation, "Format JSON tidak valid", nil, reqID))
		return
	}

	out, err := h.svc.RecordStockIn(r.Context(), tenantID, userID, in)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusCreated, commondto.NewSuccessResponse("Stok masuk (Stock In) berhasil dicatat", out, reqID))
}

func (h *InventoryHandler) HandleStockAdjust(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)
	userID := strings.TrimSpace(r.Header.Get("X-User-ID"))

	var in service.StockAdjustmentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		_ = commondto.WriteJSON(w, http.StatusBadRequest, commondto.NewErrorResponse(commondto.ErrCodeValidation, "Format JSON tidak valid", nil, reqID))
		return
	}

	out, err := h.svc.RecordStockAdjustment(r.Context(), tenantID, userID, in)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusOK, commondto.NewSuccessResponse("Penyesuaian stok (Stock Adjustment) berhasil dicatat", out, reqID))
}

func (h *InventoryHandler) HandleListOutletStocks(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)
	outletID := strings.TrimSpace(r.URL.Query().Get("outlet_id"))

	stocks, err := h.svc.ListOutletStocks(r.Context(), tenantID, outletID)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusOK, commondto.NewSuccessResponse("Posisi stok cabang berhasil dimuat", stocks, reqID))
}

func (h *InventoryHandler) HandleListStockMovements(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)
	outletID := strings.TrimSpace(r.URL.Query().Get("outlet_id"))

	movs, err := h.svc.ListStockMovements(r.Context(), tenantID, outletID)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusOK, commondto.NewSuccessResponse("Riwayat buku besar mutasi stok berhasil dimuat", movs, reqID))
}

func (h *InventoryHandler) HandleListLowStockAlerts(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)
	outletID := strings.TrimSpace(r.URL.Query().Get("outlet_id"))

	alerts, err := h.svc.ListLowStockAlerts(r.Context(), tenantID, outletID)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusOK, commondto.NewSuccessResponse("Peringatan stok menipis (low-stock alerts) berhasil dimuat", alerts, reqID))
}

func (h *InventoryHandler) HandleCreateTransfer(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)
	userID := strings.TrimSpace(r.Header.Get("X-User-ID"))

	var in service.CreateTransferInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		_ = commondto.WriteJSON(w, http.StatusBadRequest, commondto.NewErrorResponse(commondto.ErrCodeValidation, "Format JSON tidak valid", nil, reqID))
		return
	}

	tr, err := h.svc.CreateStockTransfer(r.Context(), tenantID, userID, in)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusCreated, commondto.NewSuccessResponse("Dokumen transfer stok antar cabang (DRAFT) berhasil dibuat", tr, reqID))
}

func (h *InventoryHandler) HandleDispatchTransfer(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)
	userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
	transferID := r.PathValue("id")

	tr, err := h.svc.DispatchStockTransfer(r.Context(), tenantID, userID, transferID)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusOK, commondto.NewSuccessResponse("Stok berhasil dikirim dari cabang asal (IN_TRANSIT)", tr, reqID))
}

func (h *InventoryHandler) HandleReceiveTransfer(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)
	userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
	transferID := r.PathValue("id")

	tr, err := h.svc.ReceiveStockTransfer(r.Context(), tenantID, userID, transferID)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusOK, commondto.NewSuccessResponse("Stok berhasil diterima di cabang tujuan (RECEIVED)", tr, reqID))
}

func (h *InventoryHandler) HandleListTransfers(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)

	list, err := h.svc.ListStockTransfers(r.Context(), tenantID)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusOK, commondto.NewSuccessResponse("Daftar transfer stok berhasil dimuat", list, reqID))
}

func (h *InventoryHandler) HandleReserveStock(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)

	var in service.ReserveStockInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		_ = commondto.WriteJSON(w, http.StatusBadRequest, commondto.NewErrorResponse(commondto.ErrCodeValidation, "Format JSON tidak valid", nil, reqID))
		return
	}

	res, err := h.svc.ReserveStockForOrder(r.Context(), tenantID, in)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusCreated, commondto.NewSuccessResponse("Stok berhasil dikunci sementara (RESERVED)", res, reqID))
}

func (h *InventoryHandler) HandleCommitReservation(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)
	reservationID := r.PathValue("id")

	res, err := h.svc.CommitStockReservation(r.Context(), tenantID, reservationID)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusOK, commondto.NewSuccessResponse("Reservasi stok berhasil difinalisasi (COMMITTED)", res, reqID))
}

func (h *InventoryHandler) HandleReleaseReservation(w http.ResponseWriter, r *http.Request) {
	reqID := r.Header.Get("X-Request-ID")
	tenantID := resolveTenantID(r)
	reservationID := r.PathValue("id")

	res, err := h.svc.ReleaseStockReservation(r.Context(), tenantID, reservationID)
	if err != nil {
		writeDomainError(w, err, reqID)
		return
	}
	_ = commondto.WriteJSON(w, http.StatusOK, commondto.NewSuccessResponse("Reservasi stok berhasil dilepaskan kembali (RELEASED)", res, reqID))
}

func resolveTenantID(r *http.Request) string {
	if tid := strings.TrimSpace(r.Header.Get("X-Tenant-ID")); tid != "" {
		return tid
	}
	return "tnt-default"
}

func writeDomainError(w http.ResponseWriter, err error, reqID string) {
	switch {
	case errors.Is(err, service.ErrInvalidInput), errors.Is(err, service.ErrNegativePrice), errors.Is(err, service.ErrSameOutletTransfer):
		_ = commondto.WriteJSON(w, http.StatusBadRequest, commondto.NewErrorResponse(commondto.ErrCodeValidation, err.Error(), nil, reqID))
	case errors.Is(err, repository.ErrCategoryNotFound), errors.Is(err, repository.ErrProductNotFound), errors.Is(err, repository.ErrTransferNotFound), errors.Is(err, repository.ErrReservationNotFound):
		_ = commondto.WriteJSON(w, http.StatusNotFound, commondto.NewErrorResponse(commondto.ErrCodeNotFound, err.Error(), nil, reqID))
	case errors.Is(err, repository.ErrDuplicateCategory), errors.Is(err, repository.ErrDuplicateSKU), errors.Is(err, repository.ErrInsufficientStock), errors.Is(err, service.ErrInvalidTransferSt), errors.Is(err, repository.ErrDuplicateReservation):
		_ = commondto.WriteJSON(w, http.StatusConflict, commondto.NewErrorResponse(commondto.ErrCodeConflict, err.Error(), nil, reqID))
	default:
		_ = commondto.WriteJSON(w, http.StatusInternalServerError, commondto.NewErrorResponse(commondto.ErrCodeInternalServer, err.Error(), nil, reqID))
	}
}
