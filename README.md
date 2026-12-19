# Go-Commers API

RESTful API sederhana untuk sistem e-commerce yang dibangun menggunakan **Go**, **Gin**, **GORM**, dan **PostgreSQL**.

## Fitur Utama
- **Autentikasi**: Register dan Login pengguna menggunakan JWT/Token middleware (`AuthMiddleware`).
- **Produk (CRUD)**: Mengelola data produk.
- **Kategori Produk (CRUD)**: Mengelola kategori produk.
- **Transaksi**: Membuat transaksi baru dan melihat detail transaksi beserta itemnya.
- **Profiling**: Integrasi `pprof` untuk kebutuhan debugging performa.

## Teknologi yang Digunakan
- [Go](https://go.dev/)
- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [GORM](https://gorm.io/)
- [PostgreSQL](https://www.postgresql.org/)

## Struktur Proyek
```text
go-commers/
├── configs/        # Konfigurasi koneksi database
├── handlers/       # Logika endpoint (auth, product, category, transaction)
├── middlewares/    # Middleware autentikasi
├── migrations/     # Auto-migrate skema database
├── models/         # Definisi struct/model database
├── go.mod
├── go.sum
└── main.go         # Entry point aplikasi & routing