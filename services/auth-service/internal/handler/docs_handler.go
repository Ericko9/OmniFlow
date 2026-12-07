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
  <title>OmniFlow Auth Service — OpenAPI Documentation</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = () => {
      window.ui = SwaggerUIBundle({
        url: '/api/v1/auth/openapi.yaml',
        dom_id: '#swagger-ui',
        deepLinking: true
      });
    };
  </script>
</body>
</html>`

const fallbackOpenAPISpec = `openapi: 3.0.3
info:
  title: OmniFlow Auth & Multi-Tenant RBAC Service API
  version: 1.0.0
paths:
  /api/v1/auth/register:
    post:
      summary: Register Tenant & Owner
  /api/v1/auth/login:
    post:
      summary: Login Dual-Token JWT
  /api/v1/auth/refresh:
    post:
      summary: One-Time Refresh Token Rotation
  /api/v1/auth/logout:
    post:
      summary: Revoke Session & Blacklist JTI
  /api/v1/auth/profile:
    get:
      summary: Get Authenticated Profile
  /api/v1/auth/users:
    get:
      summary: List Tenant Staff (RBAC users:read)
    post:
      summary: Create Tenant Staff (RBAC users:write)
`

// HandleOpenAPISpec menyajikan spesifikasi YAML OpenAPI 3.0 untuk auth-service.
func (h *AuthHandler) HandleOpenAPISpec(w http.ResponseWriter, r *http.Request) {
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

// HandleSwaggerUI menyajikan halaman antarmuka interaktif Swagger UI.
func (h *AuthHandler) HandleSwaggerUI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(swaggerUIHTML))
}
