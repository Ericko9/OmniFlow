// Package commondto menyediakan kontrak amplop respons HTTP standar,
// struktur error terstruktur, dan metadata paginasi untuk seluruh microservice OmniFlow.
package commondto

import (
	"encoding/json"
	"math"
	"net/http"
	"time"
)

// ErrorCode mendefinisikan konstanta kode error domain standar OmniFlow.
type ErrorCode string

const (
	ErrCodeValidation     ErrorCode = "ERR_VALIDATION"
	ErrCodeUnauthorized   ErrorCode = "ERR_UNAUTHORIZED"
	ErrCodeForbidden      ErrorCode = "ERR_FORBIDDEN"
	ErrCodeNotFound       ErrorCode = "ERR_NOT_FOUND"
	ErrCodeConflict       ErrorCode = "ERR_CONFLICT"
	ErrCodeRateLimited    ErrorCode = "ERR_RATE_LIMITED"
	ErrCodeOutOfStock     ErrorCode = "ERR_OUT_OF_STOCK"
	ErrCodeInternalServer ErrorCode = "ERR_INTERNAL_SERVER"
)

// ErrorDetail merepresentasikan detail kesalahan API yang konsisten.
type ErrorDetail struct {
	Code    ErrorCode      `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

// PaginationMeta menyimpan metadata halaman untuk respons koleksi data.
type PaginationMeta struct {
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	TotalItems  int64 `json:"total_items"`
	TotalPages  int   `json:"total_pages"`
}

// APIResponse adalah amplop JSON standar untuk seluruh endpoint REST OmniFlow.
type APIResponse[T any] struct {
	Success   bool            `json:"success"`
	Message   string          `json:"message,omitempty"`
	Data      *T              `json:"data,omitempty"`
	Meta      *PaginationMeta `json:"meta,omitempty"`
	Error     *ErrorDetail    `json:"error,omitempty"`
	RequestID string          `json:"request_id,omitempty"`
	Timestamp string          `json:"timestamp"`
}

// CalculatePagination menghitung metadata paginasi secara aman.
func CalculatePagination(page, perPage int, totalItems int64) PaginationMeta {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	totalPages := 0
	if totalItems > 0 {
		totalPages = int(math.Ceil(float64(totalItems) / float64(perPage)))
	}
	return PaginationMeta{
		CurrentPage: page,
		PerPage:     perPage,
		TotalItems:  totalItems,
		TotalPages:  totalPages,
	}
}

// NewSuccessResponse membangun objek APIResponse sukses.
func NewSuccessResponse[T any](message string, data T, requestID string) APIResponse[T] {
	return APIResponse[T]{
		Success:   true,
		Message:   message,
		Data:      &data,
		RequestID: requestID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

// NewPaginatedResponse membangun objek APIResponse dengan metadata paginasi.
func NewPaginatedResponse[T any](message string, data T, page, perPage int, totalItems int64, requestID string) APIResponse[T] {
	meta := CalculatePagination(page, perPage, totalItems)
	return APIResponse[T]{
		Success:   true,
		Message:   message,
		Data:      &data,
		Meta:      &meta,
		RequestID: requestID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

// NewErrorResponse membangun objek APIResponse gagal/error.
func NewErrorResponse(code ErrorCode, message string, details map[string]any, requestID string) APIResponse[any] {
	return APIResponse[any]{
		Success: false,
		Error: &ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
		},
		RequestID: requestID,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

// WriteJSON menulis payload sebagai application/json ke http.ResponseWriter.
func WriteJSON(w http.ResponseWriter, status int, payload any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(payload)
}
