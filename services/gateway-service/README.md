# 🛡️ OmniFlow API Gateway (`services/gateway-service`)

Layanan **API Gateway & Reverse Proxy** merupakan pintu masuk tunggal (*Single Entrypoint*) untuk seluruh trafik HTTP dari aplikasi kasir (`frontend-pos`) maupun webhook eksternal.

## ✨ Fitur Utama
1. **Dynamic Prefix Reverse Proxy (`internal/proxy`)**:
   - `/api/v1/auth/*` $\rightarrow$ `auth-service` (`:8081`)
   - `/api/v1/inventory/*` $\rightarrow$ `inventory-service` (`:8082`)
   - `/api/v1/orders/*` $\rightarrow$ `order-service` (`:8083`)
   - `/api/v1/payments/*` $\rightarrow$ `payment-service` (`:8084`)
   - `/api/v1/analytics/*` $\rightarrow$ `analytics-service` (`:8085`)
   - Dilengkapi *Circuit-Breaker Fallback* yang mengembalikan amplop JSON `502 Bad Gateway` terstandarisasi apabila layanan downstream sedang tidak aktif.
2. **Token Bucket Rate Limiter (`internal/middleware/ratelimit.go`)**:
   - Membatasi laju permintaan per IP client (`GATEWAY_RATE_LIMIT_RPS` & `GATEWAY_RATE_LIMIT_BURST`).
   - Menyertakan header `X-RateLimit-Limit`, `X-RateLimit-Remaining`, dan `Retry-After`.
3. **Zero-Trust JWT Pre-Validation & Anti-Spoofing (`internal/middleware/jwt.go`)**:
   - Membersihkan header sensitif (`X-Tenant-ID`, `X-User-ID`, `X-Outlet-ID`, `X-User-Role`) dari request eksternal sebelum memvalidasi signature HMAC-SHA256 JWT.
   - Menyuntikkan klaim identitas yang sudah terverifikasi ke header request downstream.
4. **Observability & Hardening (`internal/middleware/cors.go`)**:
   - Auto-generasi `X-Request-ID`, dukungan penuh preflight CORS, security headers (`nosniff`, `DENY`), dan *panic recovery*.

## 🧪 Menjalankan Unit Test & Benchmark
```bash
cd services/gateway-service
go test -v -race -bench=. ./...
```
