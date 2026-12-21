# Functional Specification Document (FSD)
**Nama Aplikasi:** JobTrack (Sistem Pelacakan Lamaran Pekerjaan)  
**Versi:** 1.2  
**Tech Stack:**
- **Backend:** Go (Golang) dengan **Go Fiber**
- **Template Engine:** `templ` (Type-safe HTML templating)
- **Interaktivitas Frontend:** **HTMX** (Partial page updates, modal, inline editing)
- **UI Framework:** **AdminLTE** (v3/v4 berbasis Bootstrap)
- **Tabel Data:** **DataTables.net** (Server-side processing / AJAX)
- **Database:** **PostgreSQL 16** (`pgxpool` connection pooling)
- **Kontainerisasi:** **Docker & Docker Compose** (`.env` ketat tanpa fallback)

---

## 1. Gambaran Umum & Tujuan
Aplikasi ini bertujuan membantu pencari kerja mengelola seluruh siklus lamaran pekerjaan secara terpusat—mulai dari menyimpan lowongan, melacak status seleksi (*Applied, Interview, Offer, Rejected*), mengelola jadwal wawancara, hingga menyimpan riwayat catatan dan tautan dokumen (CV/Portofolio) yang digunakan.

---

## 2. Peran Pengguna (User Roles)
Untuk versi 1.x, sistem dirancang dengan autentikasi berbasis sesi dan isolasi data per pengguna:
- **User (Pelamar):** Mengelola profil, lowongan/lamaran, jadwal interview, catatan, dan melihat analitik lamaran miliknya sendiri.

---

## 3. Arsitektur Interaksi & Koneksi Database
- **Full Page Load:** Hanya terjadi pada navigasi menu utama (Dashboard, List Lamaran, Pengaturan) menggunakan layout **AdminLTE** yang dirender oleh **Templ** melalui handler **Go Fiber**.
- **HTMX Interactions:**
  - Membuka form Tambah/Edit/Detail di dalam **Bootstrap Modal** via `hx-get`.
  - Submit form via `hx-post` / `hx-put` dengan validasi *server-side* yang mengembalikan fragment HTML (alert/inline error atau trigger tutup modal).
  - Mengubah status lamaran secara cepat (*quick status update*) tanpa reload halaman.
  - Mengirim custom HTTP Header `HX-Trigger` (contoh: `refreshTable`, `closeModal`) dari server Go Fiber agar **DataTables** otomatis melakukan `table.ajax.reload(null, false)`.
- **DataTables:** Menggunakan mode **Server-Side Processing** ke endpoint JSON Go Fiber (`/api/applications`) untuk menangani *pagination*, *sorting*, *search*, dan *filter status/platform*.
- **Database Connection Pooling (`pgxpool`):** Aplikasi menggunakan satu instance `*pgxpool.Pool` (*singleton*) yang diinisialisasi saat startup dan diinjeksikan ke seluruh repository/handler. Tidak diperbolehkan membuka dan menutup koneksi database di setiap HTTP request.

---

## 4. Kebutuhan Fungsional (Functional Requirements)

### 4.1. Modul Autentikasi
| ID | Fitur | Deskripsi | Mekanisme Teknis |
| :--- | :--- | :--- | :--- |
| FR-01 | Registrasi & Login | Pengguna mendaftar dan masuk menggunakan email & password. | Password di-hash (`bcrypt`/`argon2`), session cookie `HttpOnly` & `SameSite`. |
| FR-02 | Logout | Menghapus sesi pengguna dan mengarahkan ke halaman login. | `POST /logout` |

### 4.2. Modul Dashboard (Overview)
| ID | Fitur | Deskripsi | Komponen AdminLTE |
| :--- | :--- | :--- | :--- |
| FR-03 | Summary KPI Cards | Menampilkan jumlah: Total Lamaran, Proses Interview, Mendapat Offer, dan Ditolak. | AdminLTE *Small Box* / *Info Box* |
| FR-04 | Jadwal Terdekat | Daftar 5 jadwal wawancara atau *follow-up* terdekat dalam 7 hari ke depan. | AdminLTE *Card + Timeline/List* |
| FR-05 | Statistik Lamaran | Grafik distribusi status lamaran dan tren jumlah lamaran per bulan. | Chart.js (bawaan AdminLTE) |

### 4.3. Modul Manajemen Lamaran (Core)
| ID | Fitur | Deskripsi | Interaksi HTMX & DataTables |
| :--- | :--- | :--- | :--- |
| FR-06 | Tabel Daftar Lamaran | Menampilkan Perusahaan, Posisi, Platform, Gaji Ekspektasi, Status, Tanggal Lamar, dan Aksi. | **DataTables** server-side dengan filter dropdown Status & Platform. |
| FR-07 | Tambah Lamaran | Form input: Nama Perusahaan, Posisi, Link Lowongan, Platform, Tipe Kerja (Remote/Hybrid/On-site), Lokasi, Rentang Gaji, Tanggal Lamar, Status Awal, dan Catatan. | `hx-get="/applications/new"` ke Modal AdminLTE. Submit via `hx-post` memicu `HX-Trigger: refreshTable, closeModal`. |
| FR-08 | Edit & Detail Lamaran | Melihat rincian lengkap lamaran beserta timeline log dan memperbarui informasi. | `hx-get="/applications/{id}"` dan `hx-get="/applications/{id}/edit"`. |
| FR-09 | Quick Update Status | Mengubah status lamaran langsung dari dropdown di tabel/halaman detail. | `hx-patch="/applications/{id}/status"` mengembalikan badge terbaru + toast notifikasi. |
| FR-10 | Hapus Lamaran | Menghapus data lamaran dengan konfirmasi modal. | `hx-delete="/applications/{id}"` memicu reload DataTables. |

### 4.4. Modul Riwayat Status & Jadwal (Activity Log)
| ID | Fitur | Deskripsi |
| :--- | :--- | :--- |
| FR-11 | Timeline Perubahan Status | Setiap perubahan status lamaran otomatis tercatat ke `application_logs` dengan timestamp dalam satu transaksi database. |
| FR-12 | Manajemen Jadwal Interview | Menambahkan jadwal (tanggal, jam, link meeting/alamat, nama HR/interviewer) yang terhubung ke lamaran. |
| FR-13 | Catatan (Notes) | Menambahkan catatan bebas per lamaran (misal: *tech stack* yang ditanyakan, *feedback* interview). |

### 4.5. Modul Dokumen (Opsional / Fase 1.1)
| ID | Fitur | Deskripsi |
| :--- | :--- | :--- |
| FR-14 | Lampiran CV/Cover Letter | Mengaitkan URL dokumen CV/Cover Letter ke masing-masing lamaran. |

---

## 5. Status Workflow (Siklus Lamaran)
- `Wishlist` (`secondary`)
- `Applied` (`info`)
- `Screening` / `Assessment` (`primary`)
- `Interview HR` (`warning`)
- `Interview User` (`warning`)
- `Offer` (`success`)
- `Rejected` (`danger`)
- `Withdrawn` / `Ghosted` (`dark`)

---

## 6. Rancangan Skema Database (PostgreSQL 16)

### Tabel `users`
- `id` (`UUID` / `BIGSERIAL`, PK)
- `name` (`VARCHAR`, NOT NULL)
- `email` (`VARCHAR`, UNIQUE, NOT NULL)
- `password_hash` (`VARCHAR`, NOT NULL)
- `created_at` (`TIMESTAMPTZ`)

### Tabel `job_applications`
- `id` (`UUID` / `BIGSERIAL`, PK)
- `user_id` (FK → `users.id` ON DELETE CASCADE)
- `company_name` (`VARCHAR`, NOT NULL)
- `job_title` (`VARCHAR`, NOT NULL)
- `job_url` (`TEXT`)
- `platform` (`VARCHAR`)
- `work_mode` (`VARCHAR`) — `Remote`, `Hybrid`, `On-site`
- `location` (`VARCHAR`)
- `salary_min` (`BIGINT`, Nullable)
- `salary_max` (`BIGINT`, Nullable)
- `status` (`VARCHAR`, NOT NULL)
- `applied_date` (`DATE`)
- `resume_url` (`TEXT`, Nullable)
- `notes` (`TEXT`, Nullable)
- `created_at`, `updated_at` (`TIMESTAMPTZ`)
- **Index:** `(user_id, status, applied_date)`

### Tabel `application_logs`
- `id` (`UUID` / `BIGSERIAL`, PK)
- `application_id` (FK → `job_applications.id` ON DELETE CASCADE)
- `event_type` (`VARCHAR`, NOT NULL) — `STATUS_CHANGE`, `INTERVIEW`, `NOTE`
- `description` (`TEXT`, NOT NULL)
- `scheduled_at` (`TIMESTAMPTZ`, Nullable)
- `created_at` (`TIMESTAMPTZ`)

---

## 7. Daftar Endpoint Utama (Routing Go Fiber)

### Halaman (HTML via Templ)
- `GET /login`, `GET /register` — Halaman autentikasi
- `GET /` atau `GET /dashboard` — Halaman Dashboard AdminLTE
- `GET /applications` — Halaman Daftar Lamaran (DataTables + filter)

### Endpoint Partial HTML (HTMX)
- `GET /applications/new` — Form modal tambah lamaran
- `POST /applications` — Simpan lamaran baru (`HX-Trigger: refreshTable, closeModal`)
- `GET /applications/{id}` — Modal detail & timeline log
- `GET /applications/{id}/edit` — Form modal edit
- `PUT /applications/{id}` — Update lamaran (`HX-Trigger: refreshTable, closeModal`)
- `PATCH /applications/{id}/status` — Update status cepat + auto-insert log transaksi
- `DELETE /applications/{id}` — Hapus lamaran (`HX-Trigger: refreshTable`)
- `POST /applications/{id}/logs` — Tambah catatan atau jadwal interview

### Endpoint JSON (DataTables)
- `GET /api/applications` — Mendukung `draw`, `start`, `length`, `search[value]`, `order[0][column]`, `order[0][dir]`, plus filter `status` dan `platform`. Output JSON: `{ draw, recordsTotal, recordsFiltered, data }`.

---

## 8. Kebutuhan Non-Fungsional (NFR) & Connection Pooling

### 8.1. Keamanan & Performa
- Proteksi CSRF pada semua request non-GET (token via header `hx-headers` di tag `<body>`).
- Validasi input sisi server dan *prepared statements* / parameterized query (anti SQL injection).
- *Auto-escaping* bawaan **Templ** (anti XSS).
- Respons endpoint HTMX ditargetkan di bawah 100ms.
- Grid responsif Bootstrap/AdminLTE + opsi DataTables `responsive: true`.

### 8.2. Parameter Database Connection Pooling (`pgxpool`)
| Parameter | Nilai Default | Tujuan |
| :--- | :--- | :--- |
| `MaxConns` | `25` | Mencegah lonjakan request menghabiskan koneksi PostgreSQL. |
| `MinConns` | `5` | Menjaga koneksi tetap hangat agar latensi tetap rendah. |
| `MaxConnLifetime` | `30 menit` | Mendaur ulang koneksi secara berkala. |
| `MaxConnIdleTime` | `5 menit` | Menutup koneksi idle berlebih saat trafik rendah. |
| `HealthCheckPeriod` | `1 menit` | Memeriksa kesehatan koneksi pool secara otomatis. |
| `Context Timeout` | `5 detik` | Setiap query wajib memakai `context.WithTimeout` agar koneksi cepat kembali ke pool. |
| **Graceful Shutdown** | `pool.Close()` | Menutup seluruh koneksi dengan aman saat menerima `SIGINT` / `SIGTERM`. |

---

## 9. Arsitektur Deployment & Kontainerisasi (Docker)
- **Backend (`jobtrack_app`):** Go Fiber berjalan di dalam container berbasis `alpine:3.20` (hasil *multi-stage build*). Port aplikasi (`APP_PORT`) di-expose ke host.
- **Database (`jobtrack_db`):** PostgreSQL (`postgres:16-alpine`) berjalan dengan volume persisten (`postgres_data`). Port di-expose ke `127.0.0.1:${POSTGRES_PORT}:5432` pada host agar dapat diakses langsung menggunakan **DBeaver** secara lokal.
- **Manajemen Kredensial Ketat:** Seluruh variabel lingkungan (port & kredensial database) wajib dimuat dari file `.env` menggunakan sintaks `${VAR:?pesan_error}` di `docker-compose.yml` **tanpa nilai fallback bawaan**.
- **Healthcheck & Startup Order:** Container `jobtrack_app` menggunakan `depends_on` dengan kondisi `service_healthy` agar Go Fiber baru menginisialisasi `pgxpool` setelah PostgreSQL lolos `pg_isready`.

### 9.1. Template `.env.example`
```env
# Aplikasi Go Fiber
APP_PORT=3000

# PostgreSQL
POSTGRES_USER=jobtrack_user
POSTGRES_PASSWORD=ganti_dengan_password_kuat
POSTGRES_DB=jobtrack_db
POSTGRES_PORT=5432

# Koneksi Database untuk Go Fiber (host wajib nama service Docker: "db")
DB_HOST=db
DB_PORT=5432
```

### 9.2. Konfigurasi `docker-compose.yml`
```yaml
services:
  app:
    build:
      context: .
      dockerfile: Dockerfile
    container_name: jobtrack_app
    restart: unless-stopped
    ports:
      - "${APP_PORT:?APP_PORT belum diatur di .env}:${APP_PORT:?APP_PORT belum diatur di .env}"
    environment:
      - APP_PORT=${APP_PORT:?APP_PORT belum diatur di .env}
      - DB_HOST=${DB_HOST:?DB_HOST belum diatur di .env}
      - DB_PORT=${DB_PORT:?DB_PORT belum diatur di .env}
      - DB_USER=${POSTGRES_USER:?POSTGRES_USER belum diatur di .env}
      - DB_PASSWORD=${POSTGRES_PASSWORD:?POSTGRES_PASSWORD belum diatur di .env}
      - DB_NAME=${POSTGRES_DB:?POSTGRES_DB belum diatur di .env}
    depends_on:
      db:
        condition: service_healthy
    networks:
      - jobtrack_net

  db:
    image: postgres:16-alpine
    container_name: jobtrack_db
    restart: unless-stopped
    ports:
      - "127.0.0.1:${POSTGRES_PORT:?POSTGRES_PORT belum diatur di .env}:5432"
    environment:
      - POSTGRES_USER=${POSTGRES_USER:?POSTGRES_USER belum diatur di .env}
      - POSTGRES_PASSWORD=${POSTGRES_PASSWORD:?POSTGRES_PASSWORD belum diatur di .env}
      - POSTGRES_DB=${POSTGRES_DB:?POSTGRES_DB belum diatur di .env}
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${POSTGRES_USER} -d ${POSTGRES_DB}"]
      interval: 5s
      timeout: 5s
      retries: 5
    networks:
      - jobtrack_net

volumes:
  postgres_data:

networks:
  jobtrack_net:
    driver: bridge
```

### 9.3. Akses Database via DBeaver
Saat membuat koneksi PostgreSQL baru di **DBeaver**, gunakan nilai dari `.env`:
- **Host:** `localhost` (atau `127.0.0.1`)
- **Port:** `${POSTGRES_PORT}` (contoh: `5432`)
- **Database:** `${POSTGRES_DB}`
- **Username:** `${POSTGRES_USER}`
- **Password:** `${POSTGRES_PASSWORD}`

---

## 10. Strategi Pengujian (Unit Test & Feature Test)

Seluruh fitur inti wajib memiliki pengujian otomatis menggunakan package standar `testing` Go (`go test -v -race ./...`).

### 10.1. Unit Test (Logika Terisolasi)
Menguji *business logic* tanpa ketergantungan PostgreSQL aktif (menggunakan *interface mock/stub*):
- **Validasi Input:** Memastikan field wajib, format URL, dan rentang gaji (`salary_min <= salary_max`) tervalidasi.
- **Autentikasi & Keamanan:** Hashing/verifikasi password, pembuatan/validasi session token, dan verifikasi CSRF token.
- **Query Builder DataTables:** Parsing parameter `draw`, `start`, `length`, `search`, `order`, filter `status`/`platform`, serta *whitelisting* kolom sorting.
- **Workflow Status:** Memastikan nilai status sesuai enum valid dan pemetaan warna badge AdminLTE benar.

### 10.2. Feature / Integration Test (End-to-End Handler & DB)
Menguji alur lengkap menggunakan `app.Test(req)` bawaan **Go Fiber** dan database PostgreSQL khusus test (dengan *rollback*/cleanup per test):
- **Auth & Proteksi Route:** Request tanpa sesi ke route terproteksi wajib redirect `/login` atau mengembalikan `401`. Alur register → login (cookie `HttpOnly` & `SameSite`) → logout.
- **HTMX CRUD:** `POST`, `PUT`, `PATCH`, `DELETE` memodifikasi database dengan benar dan mengirim header `HX-Trigger` sesuai spesifikasi. `PATCH /status` wajib otomatis menambah baris `STATUS_CHANGE` di `application_logs` dalam satu transaksi.
- **DataTables JSON:** Format JSON `{ draw, recordsTotal, recordsFiltered, data }` akurat, filter/sort/pagination benar, dan isolasi data antar user terjamin.
- **Dashboard:** Angka KPI Cards dan 5 jadwal terdekat cocok dengan data uji.
- **Database Pool:** Ping startup berhasil dan query menghormati `context.WithTimeout`.

### 10.3. Konvensi Penamaan File Test
- Unit test: berdampingan dengan file sumber (`*_test.go`).
- Feature/integration test: `internal/handler/*_test.go` atau `tests/feature/*_test.go` (bisa dipisah dengan build tag `//go:build integration`).
- Setiap test wajib independen dan membersihkan data uji setelah selesai.