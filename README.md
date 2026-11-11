# OmniFlow ⚡
> Cloud-Native Event-Driven Omnichannel POS & ERP System built with Go, Python, Next.js, Kafka, Redis, and PostgreSQL.

## 🚀 Overview
OmniFlow is an enterprise-grade, high-throughput Point of Sale and ERP microservices platform designed for multi-tenant retail and F&B businesses.

```mermaid
flowchart TD
    Client["Client / Web POS (Next.js)"] --> Gateway["API Gateway (Go)"]
    Gateway --> Auth["Auth Service (Go + PostgreSQL + Redis)"]
    Gateway --> Inventory["Inventory Service (Go + Redlock)"]
    Gateway --> Order["Order Service (Go + SAGA)"]
    Gateway --> Payment["Payment Service (Python / FastAPI)"]
    Gateway --> Analytics["Analytics Service (Python + DuckDB)"]
    
    Order -.-> Broker["Message Broker (Kafka / RabbitMQ)"]
    Broker -.-> Inventory
    Broker -.-> Payment
    Broker -.-> Notification["Notification Worker (Python)"]
    Broker -.-> Analytics
```

## 📅 Roadmap 3 Bulan
Rencana lengkap 72 hari pengerjaan dapat dilihat di [ROADMAP.md](ROADMAP.md).

