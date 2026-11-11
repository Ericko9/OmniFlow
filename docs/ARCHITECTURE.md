# 📐 Dokumentasi Arsitektur OmniFlow

Dokumen ini menjelaskan prinsip rekayasa perangkat lunak dan pola sistem terdistribusi yang diterapkan pada **OmniFlow**.

---

## 1. Pola Database-per-Service & Isolasi Multi-Tenant

Setiap microservice memiliki database PostgreSQL tersendiri (`omniflow_auth`, `omniflow_inventory`, `omniflow_order`, `omniflow_payment`, `omniflow_analytics`) untuk mencegah *tight coupling* di level tabel.

Selain itu, seluruh tabel domain utama menyertakan kolom `tenant_id` (dan `outlet_id` untuk operasional toko) yang divalidasi langsung dari klaim token JWT di API Gateway dan diteruskan melalui header internal `X-Tenant-ID`.

---

## 2. Pengendalian Konkurensi Stok (Redis Distributed Lock)

Pada skenario *flash sale* atau kasir multi-outlet yang padat, beberapa transaksi dapat mencoba membeli SKU produk yang sama secara bersamaan.

`inventory-service` menerapkan:
1. **Distributed Mutex (Redlock pattern)** di Redis dengan kunci `lock:stock:{outlet_id}:{product_id}` dan TTL singkat (misal 3 detik).
2. **Optimistic Locking (`version` column)** di tabel PostgreSQL `outlet_stocks` sebagai pengaman lapis kedua:
   ```sql
   UPDATE outlet_stocks
   SET quantity_available = quantity_available - $1,
       quantity_reserved = quantity_reserved + $1,
       version = version + 1
   WHERE outlet_id = $2 AND product_id = $3
     AND quantity_available >= $1
     AND version = $4;
   ```

---

## 3. Transaksi Terdistribusi dengan SAGA Choreography

Karena transaksi mencakup lintas database (`order-service`, `inventory-service`, `payment-service`), protokol Two-Phase Commit (2PC) dihindari demi menjaga *high availability*. Sebagai gantinya digunakan **Event-Driven SAGA**:

| Langkah | Layanan | Event yang Dipublish | Compensating Action (Jika Gagal) |
| :--- | :--- | :--- | :--- |
| 1. Buat Order | `order-service` | `order.created` | Tandai order `CANCELLED` |
| 2. Reservasi Stok | `inventory-service` | `inventory.stock_reserved` / `inventory.stock_reservation_failed` | Lepas kembali stok yang di-hold (`release_stock`) |
| 3. Pembayaran | `payment-service` | `payment.succeeded` / `payment.failed` | Trigger `order.cancelled` -> Inventory mengembalikan stok |
| 4. Penyelesaian | `notification-service` | - | Kirim faktur PDF & pesan Telegram ke pemilik toko |

---

## 4. Dead-Letter Queue (DLQ) & Resiliensi Pesan

Seluruh antrean utama di RabbitMQ (`inventory.order.events.q`, `order.saga.events.q`, `notification.dispatch.q`, `analytics.ingestion.q`) dikonfigurasi dengan argumen `x-dead-letter-exchange: omniflow.dlx`. Apabila sebuah pesan gagal diproses setelah batas *retry* terlampaui, pesan tidak hilang melainkan dialihkan ke `omniflow.dead_letter.q` untuk inspeksi dan *replay*.
