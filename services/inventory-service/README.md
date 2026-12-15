# 📦 OmniFlow Inventory & Multi-Outlet Catalog Service (`inventory-service`)

Layanan manajemen katalog produk master (SKU, Barcode, Kategori, Unit), posisi stok multi-cabang (*Multi-Outlet Inventory*), buku besar mutasi gudang (*Stock Ledger*), pengiriman antar cabang (*Inter-Outlet Stock Transfer*), dan peringatan stok menipis (*Low-Stock Threshold Alerts*).

## Daftar Endpoint HTTP (`:8082`)

| Method | Path | Deskripsi |
| :--- | :--- | :--- |
| `POST` | `/api/v1/inventory/categories` | Buat kategori produk baru per tenant |
| `GET` | `/api/v1/inventory/categories` | Daftar seluruh kategori milik tenant aktif |
| `POST` | `/api/v1/inventory/products` | Tambah produk master baru (dukungan SKU unik & Barcode) |
| `GET` | `/api/v1/inventory/products` | Daftar produk atau cari via `?code=<SKU/Barcode>` |
| `PUT` | `/api/v1/inventory/products/{id}` | Perbarui harga, gambar, barcode, atau status produk |
| `POST` | `/api/v1/inventory/stocks/in` | Catat stok masuk (`STOCK_IN` / Purchase Order) ke cabang |
| `POST` | `/api/v1/inventory/stocks/adjust` | Catat penyesuaian stok opname (`ADJUSTMENT`) beserta alasan |
| `GET` | `/api/v1/inventory/stocks` | Lihat posisi stok (`on_hand`, `reserved`, `available`) per cabang |
| `GET` | `/api/v1/inventory/stocks/movements` | Riwayat buku besar mutasi stok (*audit trail*) |
| `GET` | `/api/v1/inventory/stocks/alerts` | Peringatan produk di bawah ambang batas (`LOW_STOCK` / `OUT_OF_STOCK`) |
| `POST` | `/api/v1/inventory/transfers` | Buat dokumen transfer stok antar cabang (`DRAFT`) |
| `POST` | `/api/v1/inventory/transfers/{id}/dispatch` | Kirim stok dari cabang asal (`DRAFT` -> `IN_TRANSIT`) |
| `POST` | `/api/v1/inventory/transfers/{id}/receive` | Terima stok di cabang tujuan (`IN_TRANSIT` -> `RECEIVED`) |
| `GET` | `/api/v1/inventory/transfers` | Daftar seluruh dokumen pengiriman stok antar cabang |
