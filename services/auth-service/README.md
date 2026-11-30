# 🔐 OmniFlow Auth & Multi-Tenant RBAC Service (`services/auth-service`)

Layanan **Auth & Tenant Management** menangani registrasi organisasi (*multi-tenant*), manajemen cabang toko (*outlets*), autentikasi **Dual-Token JWT**, rotasi sesi di Redis, serta kontrol akses berbasis peran (**RBAC**).

## ✨ Fitur Utama
1. **Multi-Tenant & Multi-Outlet Onboarding (`POST /api/v1/auth/register`)**:
   - Membuat entitas `Tenant` (Organisasi), `Outlet` pertama (`MAIN-01`), dan akun `Owner` dalam satu operasi atomik.
2. **Salted PBKDF2-HMAC-SHA256 Password Hashing (`internal/security/password.go`)**:
   - Derivasi kunci kriptografis 10.000 iterasi dengan perbandingan *constant-time* (`subtle.ConstantTimeCompare`).
3. **Dual-Token JWT & One-Time Refresh Rotation (`POST /api/v1/auth/login` & `/refresh`)**:
   - Menerbitkan **Access Token** berumur pendek (15 menit) dan **Refresh Token** berumur panjang (7 hari).
   - Setiap kali `/refresh` dipanggil, `SessionID (sid)` lama langsung dihapus sehingga Refresh Token yang sama tidak dapat dipakai dua kali (*Replay Attack Protection*).
4. **Instant Logout & JTI Blacklist (`POST /api/v1/auth/logout`)**:
   - Memasukkan `JTI` Access Token ke dalam daftar hitam (*blacklist*) dan menghapus sesi Refresh Token aktif.
5. **Granular Role-Based Access Control (`internal/middleware/rbac.go`)**:
   - Mendukung 5 peran utama: `OWNER`, `ADMIN`, `MANAGER`, `CASHIER`, dan `WAREHOUSE` beserta 9 permission spesifik (`orders:write`, `inventory:write`, `users:write`, dll).

## 🛣️ Daftar Endpoint
| Method | Endpoint | Auth / Permission | Deskripsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/auth/register` | Public | Pendaftaran organisasi baru, cabang pusat, dan akun Owner |
| `POST` | `/api/v1/auth/login` | Public | Login email & password, mengembalikan Access + Refresh Token |
| `POST` | `/api/v1/auth/refresh` | Public (Refresh Token) | Rotasi Refresh Token satu kali pakai |
| `POST` | `/api/v1/auth/logout` | Bearer Token | Revokasi sesi Refresh Token & blacklist Access Token JTI |
| `GET` | `/api/v1/auth/profile` | Bearer Token | Mengambil profil pengguna, organisasi, dan cabang aktif |
| `POST` | `/api/v1/auth/users` | `users:write` | Menambahkan akun staf baru (Kasir, Manajer, Gudang, Admin) |
| `GET` | `/api/v1/auth/users` | `users:read` | Menampilkan daftar staf dalam satu organisasi (Tenant) |
