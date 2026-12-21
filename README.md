# JobTrack

Sistem pelacakan lamaran pekerjaan (job application tracker) berbasis **Go Fiber + Templ + HTMX + AdminLTE + DataTables (server-side)** dan **PostgreSQL 16**.

Aplikasi ini membantu pencari kerja mengelola seluruh siklus lamaran pekerjaan — dari lowongan, status seleksi, jadwal wawancara, catatan, hingga riwayat perubahan status — dengan isolasi data per pengguna.

## Tech Stack

- **Backend:** Go (Golang) + [Go Fiber](https://gofiber.io/)
- **Template:** [templ](https://templ.guide/)
- **Interaktivitas:** HTMX
- **UI:** AdminLTE 3 + Bootstrap 4 + Bootstrap Icons
- **Tabel:** DataTables 2 (server-side processing)
- **Database:** PostgreSQL 16 (`pgxpool`)
- **Kontainerisasi:** Docker & Docker Compose

## Fitur

- **Autentikasi:** registrasi, login, logout (password di-hash bcrypt, sesi cookie `HttpOnly` + `SameSite`, perlindungan CSRF).
- **Dashboard:** KPI cards (total, proses interview, offer, ditolak), jadwal terdekat 7 hari, grafik distribusi status (Chart.js).
- **Manajemen Lamaran:** tabel DataTables server-side (pagination, search, sort, filter status/platform), tambah/edit/detail/hapus lewat modal HTMX, quick update status.
- **Riwayat & Aktivitas:** setiap perubahan status otomatis dicatat di `application_logs` dalam satu transaksi; tambah catatan/jadwal interview; timeline di modal detail.

## Menjalankan Lokal (Docker Compose)

### 1. Siapkan `.env`

Salin `.env.example` menjadi `.env` lalu atur kredensial:

```bash
cp .env.example .env
```

Isi minimal:

```env
APP_PORT=3000
POSTGRES_USER=jobtrack_user
POSTGRES_PASSWORD=ganti_password_kuat
POSTGRES_DB=jobtrack_db
POSTGRES_PORT=5432
DB_HOST=db
DB_PORT=5432
```

> `.env` tidak di-commit (`.gitignore`). Kredensial wajib diisi tanpa fallback di `docker-compose.yml`.

### 2. Build & jalankan stack

```bash
docker compose up --build -d
```

- Aplikasi: http://localhost:3000
- PostgreSQL: `127.0.0.1:${POSTGRES_PORT}` (mis. 5432) untuk DBeaver

Menekan halt:

```bash
docker compose down
# hapus juga volume (data DB):
docker compose down -v
```

Migrasi SQL dijalankan otomatis saat aplikasi pertama kali start.

### 3. Akses database via DBeaver

- Host: `localhost` / `127.0.0.1`
- Port: `${POSTGRES_PORT}` (contoh 5432)
- Database: `${POSTGRES_DB}`
- Username: `${POSTGRES_USER}`
- Password: `${POSTGRES_PASSWORD}`

## Menjalankan tanpa Docker (opsional)

Prasyarat: Go 1.26+, PostgreSQL 16, `templ` CLI.

```bash
# konfigurasi env (DB_HOST harus host PostgreSQL lokal, bukan "db")
export DB_HOST=127.0.0.1 DB_PORT=5432 DB_USER=... DB_PASSWORD=... DB_NAME=...

go mod tidy
templ generate
go run ./cmd/main.go
```

## Tes

```bash
go mod tidy
go vet ./...
go build ./...
go test -race -count=1 ./...
```

## Struktur Proyek

```
cmd/main.go                 entrypoint (Fiber, pgxpool, migrasi, graceful shutdown)
internal/
  database/                 koneksi pool + runner migrasi
  middleware/               sesi & CSRF
  model/                    domain & validasi
  repository/               query PostgreSQL (CRUD, DataTables, logs)
  handler/                  handler HTTP & auth/dashboard/aplikasi
views/
  pages/                    halaman (login, register, dashboard, lamaran)
  partials/                 form modal & detail
public/js/                  aplikasi DataTables/HTMX
migrations/                 skema PostgreSQL (up/down)
```

## Endpoint Utama

- `GET/POST /login`, `GET/POST /register`, `POST /logout`
- `GET /` atau `/dashboard`
- `GET /applications`, `GET /api/applications` (DataTables JSON)
- `GET/POST /applications/new`, `GET/PUT /applications/{id}`, `PATCH /applications/{id}/status`, `DELETE /applications/{id}`, `POST /applications/{id}/logs`

## Status Pengembangan

Saat ini seluruh fase (0–5) telah diimplementasikan dan diuji (`go vet`, `go build`, `go test -race ./...` PASS). Kredensial dan `.env` bersifat lokal dan tidak di-commit.
