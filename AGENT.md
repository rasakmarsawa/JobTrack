# AGENT.md — Panduan Eksekusi Proyek JobTrack

Dokumen ini adalah **aturan mutlak** bagi AI Agent selama membangun proyek **JobTrack**. Baca file ini dan `fsd.md` secara menyeluruh sebelum menulis atau mengubah kode.

---

## 1. Aturan Anti-Halusinasi & Sumber Kebenaran
1. **Single Source of Truth:** `fsd.md` adalah satu-satunya acuan fitur, skema DB, endpoint, arsitektur, dan pengujian. Jangan menambahkan fitur, tabel, atau dependensi di luar `fsd.md` tanpa persetujuan user.
2. **Dilarang Menebak / Mengarang:**
   - Selalu inspeksi struktur folder dan `go.mod` sebelum mengimpor package atau memanggil fungsi.
   - Jika spesifikasi ambigu atau kurang jelas, **berhenti dan tanyakan kepada user**.
3. **Tech Stack Terkunci:** Go Fiber + Templ + HTMX + AdminLTE + DataTables (server-side) + PostgreSQL 16 (`pgxpool`) + Docker Compose (`.env` wajib, tanpa fallback).
4. **Kepatuhan Kode:**
   - Setiap perubahan file `.templ` wajib diikuti `templ generate`.
   - Tidak boleh ada hardcoded credentials atau nilai fallback pada `docker-compose.yml` maupun kode Go.
   - Setiap query DB wajib memakai `context.WithTimeout` dan *parameterized query*.

---

## 2. Aturan Git & Branching (STRICT)
1. **Branch Terkunci di `dev`:**
   - Agent **HANYA BOLEH** commit dan push ke branch **`dev`**.
   - **DILARANG KERAS** melakukan commit, merge, atau push ke `main` atau `master`.
   - Dilarang menggunakan `--force` atau `--no-verify`.
2. **Verifikasi Branch Sebelum Push:**
   ```bash
   git branch --show-current
   ```
   Jika output bukan `dev`, **batalkan push segera** dan beri tahu user.
3. **Format Commit per Fase:**
   ```text
   feat(phase-X): <ringkasan singkat pencapaian fase>
   ```

---

## 3. Protokol Wajib Sebelum Push (Pre-Push Gate)
Seluruh perintah berikut **wajib** sukses (exit code `0`) sebelum `git push origin dev`:

1. Generate template (jika ada perubahan `.templ`):
   ```bash
   templ generate
   ```
2. Verifikasi modul & static analysis:
   ```bash
   go mod tidy
   go vet ./...
   ```
3. Build aplikasi:
   ```bash
   go build ./...
   ```
4. Jalankan seluruh **Unit Test & Feature Test**:
   ```bash
   go test -v -race ./...
   ```
   *(Jika ada satu test gagal, perbaiki sampai PASS. Dilarang skip/comment-out test.)*

---

## 4. Rencana Pengerjaan Per Fase

Kerjakan **satu fase dalam satu waktu**. Setelah selesai, teruji, dan ter-push ke `origin/dev`, berhenti dan laporkan ke user sebelum lanjut.

### Fase 0 — Inisialisasi Proyek & Docker Environment
- Buat struktur folder (`cmd/`, `internal/`, `public/`, `migrations/`, `tests/`).
- Buat `.env.example`, `Dockerfile`, dan `docker-compose.yml` (tanpa fallback, expose port Go Fiber & PostgreSQL untuk host/DBeaver).
- Inisialisasi `go.mod` dengan dependensi dasar (Fiber, `pgxpool`, Templ).
- **Gate:** `docker compose config` valid + `go test -v -race ./...` pass → `git push origin dev`.

### Fase 1 — Database, Migrasi & Connection Pooling
- Implementasi `pgxpool` sesuai parameter `fsd.md` + *graceful shutdown*.
- Buat migrasi SQL untuk `users`, `job_applications`, `application_logs` beserta index.
- Tulis unit/integration test koneksi pool & timeout.
- **Gate:** Semua test pass → `git push origin dev`.

### Fase 2 — Autentikasi & Layout Dasar AdminLTE + Templ
- Implementasi `GET/POST /login`, `GET/POST /register`, `POST /logout` (password hash + cookie `HttpOnly` & `SameSite`).
- Middleware autentikasi & CSRF untuk HTMX (`hx-headers`).
- Base layout AdminLTE menggunakan Templ.
- Tulis **unit test** (hashing, CSRF, session) dan **feature test** (alur auth & proteksi route).
- **Gate:** Semua test pass → `git push origin dev`.

### Fase 3 — Dashboard Overview
- Implementasi `GET /` / `GET /dashboard` (KPI Cards, 5 jadwal terdekat, Chart.js).
- Tulis **feature test** akurasi agregasi KPI dan jadwal.
- **Gate:** Semua test pass → `git push origin dev`.

### Fase 4 — Manajemen Lamaran (DataTables + HTMX CRUD)
- Implementasi `GET /api/applications` (server-side DataTables: pagination, search, sort, filter).
- Implementasi partial HTMX (`new`, `POST`, `detail`, `edit`, `PUT`, `PATCH /status`, `DELETE`) dengan header `HX-Trigger`.
- Tulis **unit test** (validasi input, query builder DataTables, enum status) dan **feature test** (CRUD HTMX, isolasi data antar user, struktur JSON DataTables).
- **Gate:** Semua test pass → `git push origin dev`.

### Fase 5 — Riwayat Status, Jadwal Interview & Catatan
- Otomatisasi `STATUS_CHANGE` di `application_logs` dalam satu transaksi DB saat status berubah.
- Implementasi `POST /applications/{id}/logs` dan tampilan timeline di modal detail.
- Tulis **feature test** transaksi status log dan penambahan jadwal/catatan.
- **Gate:** Semua test pass → `git push origin dev`.

---

## 5. Format Laporan Akhir Setiap Fase
- **Fase:** [Nomor & Nama Fase]
- **File Dibuat/Diubah:** [Daftar file]
- **Hasil Pengujian:** Ringkasan `go vet`, `go build`, dan `go test -v -race ./...` (PASS/FAIL)
- **Status Git:** Branch aktif (`dev`) dan hash commit yang sudah di-push ke `origin/dev`.
- **Menunggu Konfirmasi:** Konfirmasi lanjut ke fase berikutnya.