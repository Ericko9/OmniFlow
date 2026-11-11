# OmniFlow Microservices (`services/`)

Direktori ini menyimpan seluruh layanan backend independen (Microservices) dengan pola **Database-per-Service** dan komunikasi **Event-Driven (SAGA Pattern)**:

| Service | Bahasa / Framework | Port | Database / Storage | Tanggung Jawab Utama |
| :--- | :--- | :--- | :--- | :--- |
| `gateway-service` | Go (Gin / Reverse Proxy) | `8080` | Redis (Rate Limit) | API Gateway, Routing, Token Bucket Rate Limiting, JWT Pre-Auth |
| `auth-service` | Go | `8081` | PostgreSQL + Redis | Multi-tenant Organization, Outlet, RBAC, Dual-Token JWT Rotation |
| `inventory-service` | Go | `8082` | PostgreSQL + Redis Redlock | Katalog Produk, Multi-Outlet Stock, Atomic Stock Reservation |
| `order-service` | Go | `8083` | PostgreSQL | Pembuatan Order POS, Kalkulasi Pajak/Diskon, SAGA Orchestrator |
| `payment-service` | Python (FastAPI) | `8084` | PostgreSQL | Integrasi QRIS/VA Payment Gateway, Webhook Signature Verification |
| `notification-service` | Python (Worker) | - | RabbitMQ Consumer | Generator Invoice PDF, Notifikasi Telegram Bot & Email Kasir |
| `analytics-service` | Python (FastAPI) | `8085` | DuckDB / ClickHouse | Real-time Sales ETL Pipeline, Agregasi Revenue & Jam Sibuk |
