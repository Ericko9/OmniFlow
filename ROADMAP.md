# 🚀 OmniFlow: Roadmap & Rencana Pengerjaan Harian (3 Bulan)
> **Cloud-Native Event-Driven Omnichannel POS & ERP System**  
> **Jadwal Kerja:** Senin – Sabtu (6 Hari/Minggu, Minggu Libur) | **Total Durasi:** 12 Minggu (72 Hari Kerja Aktif: `day-01` s/d `day-72`)  
> **Repo GitHub:** https://github.com/Ericko9/OmniFlow.git

---

## 🏛️ Arsitektur & Tech Stack
- **Monorepo Management:** Turborepo / Go Workspaces
- **Core Microservices:**
  - `gateway-service` (Go / Reverse Proxy / Token Bucket Rate Limiter)
  - `auth-service` (Go + PostgreSQL + Redis)
  - `inventory-service` (Go + PostgreSQL + Redis Distributed Lock)
  - `order-service` (Go + PostgreSQL + SAGA Orchestrator)
  - `payment-service` (Python / FastAPI + Midtrans / Stripe Webhooks)
  - `notification-service` (Python / RabbitMQ Consumer + Telegram / Email)
  - `analytics-service` (Python / FastAPI + ClickHouse / DuckDB)
  - `frontend-pos` (Next.js 15, TailwindCSS, shadcn/ui)
- **Messaging & Event-Driven:** RabbitMQ / Apache Kafka
- **Observability & DevOps:** Docker Compose, Kubernetes (Helm), Prometheus, Grafana, OpenTelemetry, GitHub Actions CI/CD

---

## 📅 BULAN 1: Fondasi, Infrastruktur, Gateway & Core Auth

### Minggu 1: Setup Workspace, Fondasi Monorepo & Infra Baseline
- **day-01 (Senin):** Inisialisasi Git Repo `OmniFlow`, konfigurasi `.gitignore`, `.editorconfig`, dan struktur folder monorepo (`apps/`, `services/`, `packages/`, `deploy/`). ✅
- **day-02 (Selasa):** Setup Docker Compose lokal dasar (PostgreSQL multi-db, Redis, RabbitMQ, pgAdmin). ✅
- **day-03 (Rabu):** Setup package shared: logger terpusat (`packages/logger`) dan response formatter (`packages/common-dto` & `packages/py-common`). ✅
- **day-04 (Kamis):** Konfigurasi linter, static code analyzer (golangci-lint, ruff, eslint), dan Git pre-commit hook (lefthook). ✅
- **day-05 (Jumat):** Konfigurasi GitHub Actions CI tahap 1 (Linting checker & security scan pada Pull Request). ✅
- **day-06 (Sabtu):** Penyusunan `README.md` utama proyek dengan diagram arsitektur Mermaid dan panduan setup lokal. ✅
- *(Minggu): 🏖️ LIBUR*

### Minggu 2: API Gateway & Reverse Proxy
- **day-07 (Senin):** Scaffolding `services/gateway-service` menggunakan Go, konfigurasi environment, dan endpoint `/healthz` & `/readyz`. ✅
- **day-08 (Selasa):** Implementasi routing reverse proxy dinamis ke downstream services (`auth`, `inventory`, `order`, `payment`, `analytics`). ✅
- **day-09 (Rabu):** Implementasi Global & Per-IP Rate Limiting menggunakan Token Bucket di Gateway. ✅
- **day-10 (Kamis):** Middleware CORS, Request ID tracing generator, Security Headers, dan panic recovery. ✅
- **day-11 (Jumat):** JWT pre-validation middleware di gateway (validasi token & anti-spoofing header sebelum forward ke service). ✅
- **day-12 (Sabtu):** Unit testing gateway middleware, proxy integration test, & skrip benchmark throughput (`wrk`/`hey`). ✅
- *(Minggu): 🏖️ LIBUR*

### Minggu 3: Auth & Tenant Management Service
- **day-13 (Senin):** Scaffolding `services/auth-service`, koneksi PostgreSQL, dan setup database migration. ✅
- **day-14 (Selasa):** Perancangan skema database: Multi-tenant (Organizations, Outlets, Users, Roles, Permissions). ✅
- **day-15 (Rabu):** Implementasi Register Tenant, User, dan password hashing. ✅
- **day-16 (Kamis):** Endpoint Login dengan Dual-Token JWT (Access Token pendek & Refresh Token disimpan di Redis). ✅
- **day-17 (Jumat):** Fitur Refresh Token rotation dan endpoint Logout (Token blacklist di Redis). ✅
- **day-18 (Sabtu):** Role-Based Access Control (RBAC) middleware generator & endpoint `/api/v1/auth/profile`. ✅
- *(Minggu): 🏖️ LIBUR*

### Minggu 4: Auth Testing, Event Publishing & Integrasi Gateway
- **day-19 (Senin):** Integrasi RabbitMQ producer di `auth-service` (Event: `user.registered`, `tenant.created`). ✅
- **day-20 (Selasa):** Unit testing untuk handler dan service layer `auth-service`. ✅
- **day-21 (Rabu):** Integration test untuk auth lifecycle & token rotation. ✅
- **day-22 (Kamis):** Sambungkan routing `auth-service` ke `gateway-service` dan uji end-to-end. ✅
- **day-23 (Jumat):** Pembuatan dokumentasi OpenAPI / Swagger `auth-service`. ✅
- **day-24 (Sabtu):** Dockerfile multi-stage build untuk `gateway-service` dan `auth-service`. ✅
- *(Minggu): 🏖️ LIBUR*

---

## 📅 BULAN 2: Core Domain (Inventory, Order & Distributed Transactions)

### Minggu 5: Inventory & Catalog Service (Part 1)
- **day-25 (Senin):** Scaffolding `services/inventory-service` (Go) + database migration schema (Categories, Products, Variants, Units). ✅
- **day-26 (Selasa):** CRUD Kategori dan Produk Master (dukungan SKU barcode, gambar, status). ✅
- **day-27 (Rabu):** Skema Multi-Outlet Stock & Warehouse Management. ✅
- **day-28 (Kamis):** Endpoint Stock In (Penambahan stok masuk / PO) dan Stock Adjustment. ✅
- **day-29 (Jumat):** Endpoint Stock Transfer antar cabang/outlet (Status: Draft, In-Transit, Received). ✅
- **day-30 (Sabtu):** Validasi bisnis stok & low-stock warning threshold endpoint. ✅
- *(Minggu): 🏖️ LIBUR*

### Minggu 6: Inventory Concurrency & Event Handling (Part 2)
- **day-31 (Senin):** Implementasi Distributed Lock (Redis Redlock) untuk mencegah race condition pada pengurangan stok. ✅
- **day-32 (Selasa):** Endpoint Atomic Stock Deduction & Stock Reservation (Hold sementara saat proses checkout). ✅
- **day-33 (Rabu):** Integrasi Event Consumer di Inventory: Mendengarkan event pembatalan order untuk auto-release stock. ✅
- **day-34 (Kamis):** Unit testing concurrency (simulasi 100 concurrent requests ke 1 sisa stok). ✅
- **day-35 (Jumat):** OpenAPI docs & unit test domain logic `inventory-service`. ✅
- **day-36 (Sabtu):** Dockerfile build & integrasi routing `inventory-service` ke API Gateway. ✅
- *(Minggu): 🏖️ LIBUR*

### Minggu 7: Order Service & SAGA Pattern (Choreography)
- **day-37 (Senin):** Scaffolding `services/order-service` (Go) + skema database (Orders, Order Items, SAGA State).
- **day-38 (Selasa):** Endpoint Create Order (Draft, Pending Payment) dengan perhitungan pajak, diskon, dan subtotal.
- **day-39 (Rabu):** Implementasi SAGA Orchestrator / Choreography: Emit event `order.created` ke message broker.
- **day-40 (Kamis):** Handler konfirmasi reservasi stok dari Inventory dan transisi status order (`AWAITING_PAYMENT`).
- **day-41 (Jumat):** Handling SAGA Compensating Transaction: Jika pembayaran gagal atau stok habis, otomatis batalkan order.
- **day-42 (Sabtu):** Order Cancellation & Refund event dispatcher + unit tests.
- *(Minggu): 🏖️ LIBUR*

### Minggu 8: Payment Service & Webhook Reconciliation
- **day-43 (Senin):** Scaffolding `services/payment-service` menggunakan Python (FastAPI) + PostgreSQL.
- **day-44 (Selasa):** Skema database Payment Transactions (metode QRIS, VA, Cash, Status).
- **day-45 (Rabu):** Integrasi simulasi Payment Gateway (Midtrans / Xendit API mockup client).
- **day-46 (Kamis):** Webhook Listener dengan verifikasi signature cryptographic HMAC-SHA512 untuk payment callback.
- **day-47 (Jumat):** Publish event `payment.succeeded` dan `payment.failed` ke RabbitMQ.
- **day-48 (Sabtu):** Sambungkan loop SAGA: Order Service menerima `payment.succeeded` -> Order status berubah menjadi `COMPLETED`.
- *(Minggu): 🏖️ LIBUR*

---

## 📅 BULAN 3: Worker, Analytics, Frontend POS & DevOps Deployment

### Minggu 9: Notification Worker & Real-time Integrasi
- **day-49 (Senin):** Scaffolding `services/notification-service` (Python worker).
- **day-50 (Selasa):** Consumer event `payment.succeeded`: Generator struk/invoice digital.
- **day-51 (Rabu):** Integrasi Telegram Bot Notification (Notifikasi kasir & laporan penjualan harian ke owner).
- **day-52 (Kamis):** Integrasi Email Service (SMTP template untuk faktur pembelian).
- **day-53 (Jumat):** WebSocket Hub untuk update real-time status pembayaran QRIS ke layar kasir.
- **day-54 (Sabtu):** Stress-testing queue consumer & dead-letter queue (DLQ) handling.
- *(Minggu): 🏖️ LIBUR*

### Minggu 10: Analytics & Reporting Service
- **day-55 (Senin):** Scaffolding `services/analytics-service` (Python + DuckDB / ClickHouse).
- **day-56 (Selasa):** Consumer order events untuk ETL streaming data penjualan ke database analitik.
- **day-57 (Rabu):** Endpoint ringkasan: Total Revenue harian/mingguan/bulanan per tenant.
- **day-58 (Kamis):** Endpoint Produk Terlaris (Top Selling Items) & Analisis Jam Sibuk Toko (Peak Hours).
- **day-59 (Jumat):** Export report ke format CSV/Excel dengan streaming background task.
- **day-60 (Sabtu):** Unit testing & benchmark query agregasi analitik.
- *(Minggu): 🏖️ LIBUR*

### Minggu 11: Frontend Web POS (Next.js Kasir)
- **day-61 (Senin):** Inisialisasi `apps/frontend-pos` (Next.js 15 App Router, TailwindCSS, shadcn/ui).
- **day-62 (Selasa):** Halaman Login & Tenant Picker terintegrasi ke `auth-service`.
- **day-63 (Rabu):** Layar Kasir / POS Grid Produk dengan pencarian cepat & filter kategori.
- **day-64 (Kamis):** Keranjang Belanja (Cart state), diskon, dan kalkulasi subtotal instan.
- **day-65 (Jumat):** Modal Pembayaran (Pilihan Cash, QRIS, Transfer) & integrasi checkout ke `order-service`.
- **day-66 (Sabtu):** Halaman Riwayat Transaksi & Struk Cetak (Thermal Printer friendly CSS).
- *(Minggu): 🏖️ LIBUR*

### Minggu 12: Observability, Kubernetes (K8s) & Final Polish
- **day-67 (Senin):** Integrasi Prometheus metrics (request duration, status code, error rate) di setiap service.
- **day-68 (Selasa):** Setup Grafana Dashboard (Metrik Server, Redis stats, dan Queue latency) via Docker Compose.
- **day-69 (Rabu):** OpenTelemetry Distributed Tracing (Jaeger) untuk melacak alur transaksi dari Gateway ke Database.
- **day-70 (Kamis):** Pembuatan manifest Kubernetes (Deployment, Service, Ingress, ConfigMap, Secrets) & Helm Chart.
- **day-71 (Jumat):** GitHub Actions CD pipeline (Build Docker images & push ke GitHub Container Registry).
- **day-72 (Sabtu):** Final Polish: Dokumentasi end-to-end, arsitektur rilis v1.0.0, dan kesiapan produksi.
- *(Minggu): 🏆 SELESAI (Proyek Siap Dipamerkan di CV & LinkedIn)*
