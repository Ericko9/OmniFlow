# 🤝 Panduan Kontribusi (Contributing to OmniFlow)

Terima kasih telah berkontribusi pada pengembangan **OmniFlow**!

## 1. Standar Penamaan Branch
Gunakan penamaan branch sesuai konteks fitur atau jadwal roadmap:
- Branch fitur: `feat/<nama-service>-<fitur>` (contoh: `feat/auth-jwt-rotation`)
- Branch perbaikan: `fix/<nama-service>-<isu>`
- Branch jadwal rilis harian: `day-01` s/d `day-72`

## 2. Standar Pesan Commit (Conventional Commits)
Setiap commit wajib mengikuti spesifikasi [Conventional Commits](https://www.conventionalcommits.org/):
- `feat(scope): menambahkan fitur baru`
- `fix(scope): memperbaiki bug`
- `chore(scope): pembaruan konfigurasi / dependensi`
- `docs(scope): perubahan dokumentasi`
- `test(scope): penambahan atau perbaikan unit/integration test`
- `ci(scope): perubahan pipeline CI/CD`

Gunakan perintah berikut untuk mengaktifkan Git hook lokal:
```bash
npx lefthook install
```

## 3. Pemeriksaan Sebelum Pull Request
Pastikan seluruh pengujian dan linter lulus sebelum mendorong perubahan:
```bash
make lint
make test
```
