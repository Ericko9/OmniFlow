package handler

import (
	"net/http"
	"os"
	"path/filepath"
)

const swaggerUIHTML = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <title>OmniFlow Inventory Service — OpenAPI Documentation</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = () => {
      window.ui = SwaggerUIBundle({
        url: '/api/v1/inventory/openapi.yaml',
        dom_id: '#swagger-ui',
        deepLinking: true
      });
    };
  </script>
</body>
</html>`

const fallbackOpenAPISpec = `openapi: 3.0.3
info:
  title: OmniFlow Inventory, Multi-Outlet Warehouse & SAGA Stock Reservation API
  version: 1.0.0
paths:
  /api/v1/inventory/categories:
    get:
      summary: List Categories
    post:
      summary: Create Category
  /api/v1/inventory/products:
    get:
      summary: List or Lookup Products
    post:
      summary: Create Master Product
  /api/v1/inventory/stocks/in:
    post:
      summary: Record Stock In (PO)
  /api/v1/inventory/reservations:
    post:
      summary: Atomic SAGA Stock Reservation
`

// HandleOpenAPISpec menyajikan spesifikasi YAML OpenAPI 3.0 untuk inventory-service.
func (h *InventoryHandler) HandleOpenAPISpec(w http.ResponseWriter, _ *http.Request) {
	candidates := []string{
		"api/openapi.yaml",
		filepath.Join("..", "..", "api", "openapi.yaml"),
	}

	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	for _, p := range candidates {
		if raw, err := os.ReadFile(p); err == nil && len(raw) > 0 {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(raw)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(fallbackOpenAPISpec))
}

// HandleSwaggerUI menyajikan halaman antarmuka interaktif Swagger UI untuk inventory-service.
func (h *InventoryHandler) HandleSwaggerUI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(swaggerUIHTML))
}
