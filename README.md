# ⚡ OmniFlow — Cloud-Native Event-Driven Omnichannel POS & ERP

[![OmniFlow CI](https://github.com/Ericko9/OmniFlow/actions/workflows/ci.yml/badge.svg)](https://github.com/Ericko9/OmniFlow/actions/workflows/ci.yml)
[![Drip Release Scheduler](https://github.com/Ericko9/OmniFlow/actions/workflows/daily-release.yml/badge.svg)](https://github.com/Ericko9/OmniFlow/actions/workflows/daily-release.yml)
[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Python Version](https://img.shields.io/badge/Python-3.11+-3776AB?logo=python&logoColor=white)](https://www.python.org/)
[![Next.js](https://img.shields.io/badge/Next.js-15-black?logo=next.js)](https://nextjs.org/)
[![License: MIT](https://img.shields.io/badge/License-MIT-emerald.svg)](LICENSE)

**OmniFlow** adalah platform **Point of Sale (POS) & Enterprise Resource Planning (ERP) Omnichannel** berkinerja tinggi berbasis arsitektur **Microservices & Event-Driven (SAGA Pattern)**. Dirancang untuk menangani transaksi ritel multi-cabang (multi-tenant & multi-outlet) dengan garansi konsistensi stok terdistribusi.

---

## 🏛️ Arsitektur Sistem (System Topology)

```mermaid
flowchart TD
    subgraph ClientLayer["🖥️ Client & Cashier Layer"]
        WebPOS["Frontend Web POS & Backoffice (Next.js 15)"]
        WebhookExt["Payment Gateway Webhook (Midtrans / Xendit)"]
    end

    subgraph EdgeLayer["🛡️ API Gateway Layer"]
        Gateway["Gateway Service (Go)\nRate Limiter • JWT Pre-Auth • Reverse Proxy"]
    end

    subgraph CoreServices["⚙️ Core Domain Microservices"]
        Auth["Auth Service (Go)\nMulti-Tenant RBAC & Token Rotation"]
        Inventory["Inventory Service (Go)\nCatalog & Atomic Stock Reservation"]
        Order["Order Service (Go)\nCheckout & SAGA Choreography"]
        Payment["Payment Service (Python / FastAPI)\nQRIS / VA & Signature Verification"]
        Analytics["Analytics Service (Python / FastAPI)\nReal-Time OLAP & Revenue Insights"]
        Notification["Notification Worker (Python)\nPDF Invoice • Telegram & Email"]
    end

    subgraph DataAndMessaging["🗄️ Data Persistence & Event Backbone"]
        PG[("PostgreSQL 16\nDatabase-per-Service")]
        Redis[("Redis 7.4\nRedlock & Token Blacklist")]
        RabbitMQ[["RabbitMQ 3.13\nTopic Exchange & DLQ"]]
        DuckDB[("DuckDB / ClickHouse\nAnalytical Storage")]
    end

    WebPOS -->|HTTPS / REST| Gateway
    WebhookExt -->|Webhook Callback| Gateway

    Gateway --> Auth
    Gateway --> Inventory
    Gateway --> Order
    Gateway --> Payment
    Gateway --> Analytics

    Auth --> PG
    Auth --> Redis
    Inventory --> PG
    Inventory --> Redis
    Order --> PG
    Payment --> PG
    Analytics --> DuckDB

    Order <-->|Publish & Consume| RabbitMQ
    Inventory <-->|Publish & Consume| RabbitMQ
    Payment <-->|Publish & Consume| RabbitMQ
    RabbitMQ -->|Consume Events| Notification
    RabbitMQ -->|Stream Events| Analytics
```

---

## 🔄 Alur Transaksi SAGA (Order & Atomic Stock Reservation)

```mermaid
sequenceDiagram
    autonumber
    actor Cashier as Kasir (Web POS)
    participant GW as API Gateway
    participant ORD as Order Service
    participant MQ as RabbitMQ (omniflow.events)
    participant INV as Inventory Service (Redlock)
    participant PAY as Payment Service
    participant NOTIF as Notification Worker

    Cashier->>GW: POST /api/v1/orders (Checkout Cart)
    GW->>ORD: Forward Request + Tenant Context
    ORD->>ORD: Simpan Order (Status: PENDING_RESERVATION)
    ORD-->>MQ: Publish Event `order.created`
    ORD-->>Cashier: HTTP 202 Accepted (Order ID)

    MQ->>INV: Consume `order.created`
    INV->>INV: Acquire Redis Distributed Lock per SKU
    alt Stok Mencukupi
        INV->>INV: Kurangi / Reserve Stok Outlet
        INV-->>MQ: Publish Event `inventory.stock_reserved`
        MQ->>ORD: Consume `inventory.stock_reserved`
        ORD->>ORD: Update Status -> AWAITING_PAYMENT
    else Stok Habis (Out of Stock)
        INV-->>MQ: Publish Event `inventory.stock_reservation_failed`
        MQ->>ORD: Consume `inventory.stock_reservation_failed`
        ORD->>ORD: Compensating Action -> Status: CANCELLED_OUT_OF_STOCK
    end

    PAY->>MQ: Webhook QRIS Paid -> Publish `payment.succeeded`
    MQ->>ORD: Consume `payment.succeeded` -> Status: COMPLETED
    MQ->>NOTIF: Consume `payment.succeeded` -> Kirim Struk PDF & Notifikasi Telegram
```

---

## 📂 Struktur Monorepo

```text
OmniFlow/
├── apps/
│   └── frontend-pos/          # Aplikasi Web Kasir & Dashboard ERP (Next.js 15)
├── services/
│   ├── gateway-service/       # API Gateway, Rate Limiting & Reverse Proxy (Go)
│   ├── auth-service/          # Multi-Tenant Auth, Outlet & RBAC (Go)
│   ├── inventory-service/     # Manajemen Katalog, Gudang & Redis Redlock (Go)
│   ├── order-service/         # Transaksi POS & SAGA Orchestrator (Go)
│   ├── payment-service/       # Integrasi QRIS/VA & Webhook Verifier (Python/FastAPI)
│   ├── notification-service/  # Async Consumer untuk Invoice PDF & Telegram (Python)
│   └── analytics-service/     # Agregasi Penjualan & Laporan OLAP (Python/FastAPI)
├── packages/
│   ├── logger/                # Structured JSON slog Logger + Trace Propagation (Go)
│   ├── common-dto/            # Standar Response Envelope & Event Contracts (Go)
│   └── py-common/             # Pustaka Logger & Response Envelope (Python)
├── deploy/
│   ├── docker/                # Init Multi-DB PostgreSQL, Topologi RabbitMQ, pgAdmin
│   ├── k8s/                   # Manifest Kubernetes & Helm Charts
│   └── monitoring/            # Konfigurasi Prometheus, Grafana & OpenTelemetry
├── docs/
│   └── ARCHITECTURE.md        # Dokumentasi Detail Desain Sistem & SAGA
├── scripts/
│   ├── drip_release.py        # Otomatisasi Scheduled Release GitHub Actions
│   └── verify-commit-msg.sh   # Validator Conventional Commits
├── docker-compose.yml         # Stack Infrastruktur Lokal Lengkap
├── go.work                    # Konfigurasi Go Multi-Module Workspace
├── Makefile                   # Orkestrasi Perintah Build, Test, Lint & Docker
└── ROADMAP.md                 # Rencana Kerja Harian 3 Bulan (72 Hari Kerja)
```

---

## 🔌 Matriks Port Layanan & Infrastruktur

| Komponen | Kategori | Port Default | Endpoint Lokal / Keterangan |
| :--- | :--- | :--- | :--- |
| **`gateway-service`** | Microservice (Go) | `8080` | `http://localhost:8080` (Entrypoint utama API) |
| **`auth-service`** | Microservice (Go) | `8081` | `http://localhost:8081` |
| **`inventory-service`** | Microservice (Go) | `8082` | `http://localhost:8082` |
| **`order-service`** | Microservice (Go) | `8083` | `http://localhost:8083` |
| **`payment-service`** | Microservice (Python) | `8084` | `http://localhost:8084` |
| **`analytics-service`** | Microservice (Python) | `8085` | `http://localhost:8085` |
| **`frontend-pos`** | Web App (Next.js) | `3000` | `http://localhost:3000` |
| **PostgreSQL 16** | Database Cluster | `5432` | 5 Database terisolasi (`omniflow_*`) |
| **Redis 7.4** | Cache & Redlock | `6379` | AOF Persistence aktif |
| **RabbitMQ 3.13** | Message Broker | `5672` / `15672` | Management UI: `http://localhost:15672` |
| **pgAdmin 4** | DB Management UI | `5050` | Web UI: `http://localhost:5050` |

---

## 🚀 Panduan Cepat (Quickstart Local Setup)

### 1. Prasyarat
- **Docker** & **Docker Compose** v2+
- **Go** >= 1.22
- **Python** >= 3.11
- **Node.js** >= 20.x

### 2. Konfigurasi Environment
Salin berkas template `.env.example` menjadi `.env`:
```bash
cp .env.example .env
```

### 3. Jalankan Infrastruktur Lokal
Nyalakan PostgreSQL (otomatis membuat 5 database layanan), Redis, RabbitMQ (otomatis memuat exchange & queue), serta pgAdmin:
```bash
make up
# Atau: docker compose up -d
```

### 4. Jalankan Pengujian & Linter
```bash
# Jalankan seluruh unit test Go dan Python
make test

# Jalankan static code analysis
make lint
```

---

## 📚 Dokumentasi Tambahan
- [📐 Arsitektur Mendalam & Pola Desain (`docs/ARCHITECTURE.md`)](docs/ARCHITECTURE.md)
- [📅 Roadmap Pengerjaan 3 Bulan (`ROADMAP.md`)](ROADMAP.md)
- [🤝 Panduan Kontribusi (`CONTRIBUTING.md`)](CONTRIBUTING.md)

---

## 📄 Lisensi
Didistribusikan di bawah Lisensi MIT. Lihat berkas [`LICENSE`](LICENSE) untuk informasi selengkapnya.
