# Go Book API

  Go Book API adalah project API sederhana menggunakan bahasa Go (Golang) dengan fitur autentikasi, CRUD buku, integrasi third-party API dengan circuit breaker dan Redis cache, serta rate limiter.

  ## Fitur Utama

  ### Authentication
  - Login
  - Register
  - Menggunakan JWT untuk autentikasi
  - Hash password menggunakan bcrypt

  ### CRUD Buku
  - Entitas Buku dengan field: ID, Judul, Penulis, TahunTerbit, Deskripsi
  - Implementasi endpoint: Create, Read, Update, Delete
  - Validasi input

  ### Third-Party API (Quotes API)
  - Endpoint untuk memanggil third-party public API (Quotes API)
  - Circuit Breaker untuk mencegah pemanggilan berulang saat error
  - Cache Redis untuk menyimpan response sementara

  ### Rate Limiter
  - Batasi jumlah request per user (IP atau user ID) - 60 request per menit

  ### Redis
  - Cache untuk response third-party API
  - (Opsional) Session / token blacklist jika logout dibutuhkan

  ### Database
  - PostgreSQL untuk menyimpan data user dan buku

  ## Struktur Project

  ```
  /project-root
  ├── cmd/
  │   └── main.go
  ├── internal/
  │   ├── handler/
  │   ├── service/
  │   ├── repository/
  │   ├── model/
  │   ├── middleware/
  │   └── config/
  ├── pkg/
  │   └── utils/
  ├── docker-compose.yml
  ├── Dockerfile
  ├── go.mod
  ├── .env
  └── README.md
  ```

  ## Teknologi yang Digunakan

  - Go (Golang)
  - Gin Web Framework
  - PostgreSQL
  - Redis
  - JWT
  - bcrypt
  - Circuit Breaker (gobreaker)
  - Rate Limiter (ulule/limiter)
  - Docker & Docker Compose

  ## Cara Menjalankan

  ### Menggunakan Docker Compose

  1. Pastikan Docker dan Docker Compose sudah terinstal di sistem Anda
  2. Clone repository ini
  3. Buat file `.env` berdasarkan contoh yang ada
  4. Jalankan dengan Docker Compose:

  ```bash
  docker-compose up -d
  ```

  ### Menjalankan Secara Lokal

  1. Pastikan Go sudah terinstal di sistem Anda
  2. Pastikan PostgreSQL dan Redis sudah berjalan
  3. Clone repository ini
  4. Buat file `.env` dan sesuaikan konfigurasi
  5. Install dependensi:

  ```bash
  go mod download
  ```

  6. Jalankan aplikasi:

  ```bash
  go run cmd/main.go
  ```

  ## API Endpoints

  ### Authentication

  - `POST /api/register` - Register user baru
  - `POST /api/login` - Login user
  - `GET /api/profile` - Mendapatkan profil user (memerlukan autentikasi)

  ### Books

  - `GET /api/books` - Mendapatkan semua buku (memerlukan autentikasi)
  - `GET /api/books/:id` - Mendapatkan buku berdasarkan ID (memerlukan autentikasi)
  - `POST /api/books` - Membuat buku baru (memerlukan autentikasi)
  - `PUT /api/books/:id` - Mengupdate buku (memerlukan autentikasi)
  - `DELETE /api/books/:id` - Menghapus buku (memerlukan autentikasi)

  ### Quotes

  - `GET /api/quotes/random` - Mendapatkan quote acak (memerlukan autentikasi)

  ## Testing

  Untuk menjalankan unit test:

  ```bash
  go test ./...
  ```

  ## Kontribusi

  Kontribusi selalu diterima. Silakan buat pull request atau issue untuk perbaikan atau penambahan fitur.

  ## Lisensi

  MIT