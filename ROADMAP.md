# 🚀 OmniFlow: Roadmap & Rencana Pengerjaan Harian (3 Bulan)
> **Cloud-Native Event-Driven Omnichannel POS & ERP System**  
> **Jadwal Kerja:** Senin – Sabtu (6 Hari/Minggu, Minggu Libur) | **Total Durasi:** 12 Minggu (~72 Hari Kerja Aktif)
> **Repo github :** https://github.com/Ericko9/OmniFlow.git

---

## 🏛️ Arsitektur & Tech Stack
- **Monorepo Management:** Turborepo / Go Workspaces
- **Core Microservices:**
  - `gateway-service` (Go / Gin / Reverse Proxy)
  - `auth-service` (Go + PostgreSQL + Redis)
  - `inventory-service` (Go + PostgreSQL + Redis Distributed Lock)
  - `order-service` (Go + PostgreSQL + SAGA Orchestrator)
  - `payment-service` (Python / FastAPI + Midtrans / Stripe Webhooks)
  - `notification-service` (Python / Celery / RabbitMQ / Kafka Consumer + Telegram / Email)
  - `analytics-service` (Python / FastAPI + ClickHouse / DuckDB)
  - `frontend-pos` (Next.js 15, TailwindCSS, shadcn/ui)
- **Messaging & Event-Driven:** Apache Kafka / RabbitMQ
- **Observability & DevOps:** Docker Compose, Kubernetes (Helm), Prometheus, Grafana, OpenTelemetry, GitHub Actions CI/CD

---

## 📅 BULAN 1: Fondasi, Infrastruktur, Gateway & Core Auth

### Minggu 1: Setup Workspace, Fondasi Monorepo & Infra Baseline
- **Hari 01 (Senin):** Inisialisasi Git Repo `OmniFlow`, konfigurasi `.gitignore`, `.editorconfig`, dan struktur folder monorepo (`apps/`, `services/`, `packages/`, `deploy/`).
- **Hari 02 (Selasa):** Setup Docker Compose lokal dasar (PostgreSQL multi-db, Redis, RabbitMQ/Kafka, pgAdmin).
- **Hari 03 (Rabu):** Setup package shared: logger terpusat (`packages/logger`) dan response formatter (`packages/common-dto`).
- **Hari 04 (Kamis):** Konfigurasi linter, static code analyzer (golangci-lint, ruff, eslint), dan Git pre-commit hook (Husky/lefthook).
- **Hari 05 (Jumat):** Konfigurasi GitHub Actions CI tahap 1 (Linting checker & security scan pada Pull Request).
- **Hari 06 (Sabtu):** Penyusunan README.md utama proyek dengan diagram arsitektur Mermaid dan panduan setup lokal.
- **Hari 07 (Minggu):** 🏖️ *LIBUR*

### Minggu 2: API Gateway & Reverse Proxy
- **Hari 08 (Senin):** Scaffolding `services/gateway-service` menggunakan Go (Gin/Fiber).
- **Hari 09 (Selasa):** Implementasi routing reverse proxy dinamis ke downstream services.
- **Hari 10 (Rabu):** Implementasi Global Rate Limiting menggunakan Redis Token Bucket di Gateway.
- **Hari 11 (Kamis):** Middleware CORS, Request ID tracing generator, dan structured access logger.
- **Hari 12 (Jumat):** JWT pre-validation middleware di gateway (validasi token sebelum forward ke service).
- **Hari 13 (Sabtu):** Unit testing gateway middleware & benchmark throughput menggunakan `wrk`/`hey`.
- **Hari 14 (Minggu):** 🏖️ *LIBUR*

### Minggu 3: Auth & Tenant Management Service
- **Hari 15 (Senin):** Scaffolding `services/auth-service`, koneksi PostgreSQL, dan setup database migration (golang-migrate).
- **Hari 16 (Selasa):** Perancangan skema database: Multi-tenant (Organization/Company, Outlets, Users, Roles, Permissions).
- **Hari 17 (Rabu):** Implementasi Register Tenant, User, dan password hashing (Argon2id / Bcrypt).
- **Hari 18 (Kamis):** Endpoint Login dengan Dual-Token JWT (Access Token pendek & Refresh Token disimpan di Redis).
- **Hari 19 (Jumat):** Fitur Refresh Token rotation dan endpoint Logout (Token blacklist di Redis).
- **Hari 20 (Sabtu):** Role-Based Access Control (RBAC) middleware generator & endpoint `/auth/profile`.
- **Hari 21 (Minggu):** 🏖️ *LIBUR*

### Minggu 4: Auth Testing, Event Publishing & Integrasi Gateway
- **Hari 22 (Senin):** Integrasi RabbitMQ/Kafka producer di `auth-service` (Event: `user.registered`, `tenant.created`).
- **Hari 23 (Selasa):** Unit testing untuk handler dan service layer `auth-service`.
- **Hari 24 (Rabu):** Integration test database PostgreSQL & Redis untuk auth lifecycle.
- **Hari 25 (Kamis):** Sambungkan routing `auth-service` ke `gateway-service` dan uji end-to-end via Postman.
- **Hari 26 (Jumat):** Pembuatan Postman / Bruno API Collection otomatis & Swagger OpenAPI documentation.
- **Hari 27 (Sabtu):** Dockerfile multi-stage build untuk `gateway-service` dan `auth-service`.
- **Hari 28 (Minggu):** 🏖️ *LIBUR*

---

## 📅 BULAN 2: Core Domain (Inventory, Order & Distributed Transactions)

### Minggu 5: Inventory & Catalog Service (Part 1)
- **Hari 29 (Senin):** Scaffolding `services/inventory-service` (Go) + database migration schema (Categories, Products, Variants, Units).
- **Hari 30 (Selasa):** CRUD Kategori dan Produk Master (dukungan SKU barcode, gambar, status).
- **Hari 31 (Rabu):** Skema Multi-Outlet Stock & Warehouse Management.
- **Hari 32 (Kamis):** Endpoint Stock In (Penambahan stok masuk / PO) dan Stock Adjustment.
- **Hari 33 (Jumat):** Endpoint Stock Transfer antar cabang/outlet (Status: Draft, In-Transit, Received).
- **Hari 34 (Sabtu):** Validasi bisnis stok & low-stock warning threshold endpoint.
- **Hari 35 (Minggu):** 🏖️ *LIBUR*

### Minggu 6: Inventory Concurrency & Event Handling (Part 2)
- **Hari 36 (Senin):** Implementasi Distributed Lock (Redis Redlock) untuk mencegah race condition pada pengurangan stok.
- **Hari 37 (Selasa):** Endpoint Atomic Stock Deduction & Stock Reservation (Hold sementara saat proses checkout).
- **Hari 38 (Rabu):** Integrasi Event Consumer di Inventory: Mendengarkan event pembatalan order untuk auto-release stock.
- **Hari 39 (Kamis):** Unit testing concurrency (simulasi 100 concurrent requests ke 1 sisa stok).
- **Hari 40 (Jumat):** Swagger OpenAPI docs & unit test domain logic `inventory-service`.
- **Hari 41 (Sabtu):** Dockerfile build & integrasi routing `inventory-service` ke API Gateway.
- **Hari 42 (Minggu):** 🏖️ *LIBUR*

### Minggu 7: Order Service & SAGA Pattern (Choreography)
- **Hari 43 (Senin):** Scaffolding `services/order-service` (Go) + skema database (Orders, Order Items, SAGA State).
- **Hari 44 (Selasa):** Endpoint Create Order (Draft, Pending Payment) dengan perhitungan pajak, diskon, dan subtotal.
- **Hari 45 (Rabu):** Implementasi SAGA Orchestrator / Choreography: Emit event `order.created` ke message broker.
- **Hari 46 (Kamis):** Handler konfirmasi reservasi stok dari Inventory dan transisi status order (`Awaiting Payment`).
- **Hari 47 (Jumat):** Handling SAGA Compensating Transaction: Jika pembayaran gagal atau stok habis, otomatis batalkan order.
- **Hari 48 (Sabtu):** Order Cancellation & Refund event dispatcher.
- **Hari 49 (Minggu):** 🏖️ *LIBUR*

### Minggu 8: Payment Service & Webhook Reconciliation
- **Hari 50 (Senin):** Scaffolding `services/payment-service` menggunakan Python (FastAPI) + PostgreSQL.
- **Hari 51 (Selasa):** Skema database Payment Transactions (metode QRIS, VA, Cash, Status).
- **Hari 52 (Rabu):** Integrasi simulasi Payment Gateway (Midtrans / Xendit API mockup client).
- **Hari 53 (Kamis):** Webhook Listener dengan verifikasi signature cryptographic untuk payment callback.
- **Hari 54 (Jumat):** Publish event `payment.success` dan `payment.failed` ke RabbitMQ/Kafka.
- **Hari 55 (Sabtu):** Sambungkan loop SAGA: Order Service menerima `payment.success` -> Order status berubah menjadi `Completed`.
- **Hari 56 (Minggu):** 🏖️ *LIBUR*

---

## 📅 BULAN 3: Worker, Analytics, Frontend POS & DevOps Deployment

### Minggu 9: Notification Worker & Real-time Integrasi
- **Hari 57 (Senin):** Scaffolding `services/notification-service` (Python worker).
- **Hari 58 (Selasa):** Consumer event `payment.success`: Generate struk/invoice digital (PDF generation).
- **Hari 59 (Rabu):** Integrasi Telegram Bot Notification (Notifikasi kasir & laporan penjualan harian ke owner).
- **Hari 60 (Kamis):** Integrasi Email Service (SMTP / SendGrid template untuk faktur pembelian).
- **Hari 61 (Jumat):** WebSocket Hub di Gateway / Notification untuk update real-time status order ke layar kasir.
- **Hari 62 (Sabtu):** Stress-testing queue consumer & dead-letter queue (DLQ) handling.
- **Hari 63 (Minggu):** 🏖️ *LIBUR*

### Minggu 10: Analytics & Reporting Service
- **Hari 64 (Senin):** Scaffolding `services/analytics-service` (Python + DuckDB / ClickHouse).
- **Hari 65 (Selasa):** Consumer order events untuk ETL streaming data penjualan ke database analitik.
- **Hari 66 (Rabu):** Endpoint ringkasan: Total Revenue harian/mingguan/bulanan per tenant.
- **Hari 67 (Kamis):** Endpoint Produk Terlaris (Top Selling Items) & Analisis Jam Sibuk Toko (Peak Hours).
- **Hari 68 (Jumat):** Export report ke format CSV/Excel dengan streaming background task.
- **Hari 69 (Sabtu):** Unit testing & benchmark query agregasi jutaan data record.
- **Hari 70 (Minggu):** 🏖️ *LIBUR*

### Minggu 11: Frontend Web POS (Next.js Kasir)
- **Hari 71 (Senin):** Inisialisasi `apps/frontend-pos` (Next.js 15 App Router, TailwindCSS, shadcn/ui).
- **Hari 72 (Selasa):** Halaman Login & Tenant Picker terintegrasi ke `auth-service`.
- **Hari 73 (Rabu):** Layar Kasir / POS Grid Produk dengan pencarian cepat & filter kategori.
- **Hari 74 (Kamis):** Keranjang Belanja (Cart state), diskon, dan kalkulasi subtotal instan.
- **Hari 75 (Jumat):** Modal Pembayaran (Pilihan Cash, QRIS, Transfer) & integrasi checkout ke `order-service`.
- **Hari 76 (Sabtu):** Halaman Riwayat Transaksi & Struk Cetak (Thermal Printer friendly CSS).
- **Hari 77 (Minggu):** 🏖️ *LIBUR*

### Minggu 12: Observability, Kubernetes (K8s) & Final Polish
- **Hari 78 (Senin):** Integrasi Prometheus metrics (request duration, status code, error rate) di setiap service.
- **Hari 79 (Selasa):** Setup Grafana Dashboard (Metrik Server, Redis stats, dan Queue latency) via Docker Compose.
- **Hari 80 (Rabu):** OpenTelemetry Distributed Tracing (Jaeger) untuk melacak alur transaksi dari Gateway ke Database.
- **Hari 81 (Kamis):** Pembuatan manifest Kubernetes (Deployment, Service, Ingress, ConfigMap, Secrets) & Helm Chart.
- **Hari 82 (Jumat):** GitHub Actions CD pipeline (Build Docker images & push ke GitHub Container Registry / Docker Hub).
- **Hari 83 (Sabtu):** Final Polish: Badges di README (Build passing, code coverage), Demo GIF / Screenshots, lisensi MIT.
- **Hari 84 (Minggu):** 🏆 *SELESAI (Proyek Siap Dipamerkan di CV & LinkedIn)*

