# MVP.md — Taxi Talaud (Kepulauan Talaud Only)

Dokumen ini dirancang sebagai **Single Source of Truth (SSOT)** untuk AI coding agent maupun developer manusia dalam membangun, menguji, dan men-deploy **Taxi Talaud**.

---

## 1. Ringkasan Produk & Batasan Wilayah

- **Nama Produk:** Taxi Talaud
- **Cakupan Wilayah (Hard Geo-Fence):** Hanya **Kabupaten Kepulauan Talaud, Sulawesi Utara** (termasuk pulau-pulau utama seperti Karakelang/Melonguane, Salibabu/Lirung, Kabaruan, dll., dengan validasi bounding box + polygon geofence di backend & client).
- **Aplikasi Mobile (1 App, Multi-Role):**
  - **Kotlin + Jetpack Compose** (Android).
  - **Role `PASSENGER` (Penumpang):** Cari titik jemput/tujuan di Talaud, estimasi tarif, pesan taksi/ojek-taksi, lacak driver real-time, riwayat perjalanan.
  - **Role `DRIVER` (Driver):** Toggle Online/Offline, terima/tolak order, navigasi ke titik jemput & tujuan, update status trip, rekap pendapatan harian.
  - **Role Switching / Onboarding:** Akun bisa memiliki profil/role yang dikelola backend (RBAC + claim/session), dengan UX switch role jika diizinkan admin (atau lock per akun sesuai kebijakan).
- **Admin Dashboard (Web):**
  - **Nuxt (Vue 3) + Nuxt UI**.
  - Manajemen user & verifikasi driver, monitoring trip aktif & peta Talaud, pengaturan tarif & geofence, audit log, manajemen pengumuman/area pelabuhan.

---

## 2. Tech Stack & Standar Engineering

| Layer | Teknologi | Catatan |
|---|---|---|
| Backend API | **Golang** (Go 1.23+, Chi/Gin/Echo + Clean/Hexagonal Architecture) | REST + WebSocket/SSE untuk live tracking & dispatch |
| Cache / Geo / PubSub | **Redis** (Redis 7+) | `GEOADD`/`GEORADIUS`/`GEOSEARCH` lokasi driver, rate limit, lock dispatch, pub/sub |
| Database | **PostgreSQL + PostGIS** | Data transaksional, geofence polygon Talaud, riwayat trip, ledger |
| Mobile App | **Kotlin + Jetpack Compose** | Material 3, MVVM/MVI, Retrofit/Ktor, WebSocket, Map SDK / Tile offline-friendly |
| Admin Web | **Nuxt + Nuxt UI** | SSR/SPA, Tailwind, Auth guard, live table/map |
| API Docs | **Scalar** (`@scalar/api-reference` / Go embedded UI) | OpenAPI 3.1 spec served at `/docs` |
| Unit Testing | Go: `testing` + `testify` + `sqlmock`/`miniredis`; Kotlin: `JUnit5` + `MockK` + `Turbine`; Nuxt: `Vitest` | Coverage gate minimum di CI |
| UI Testing | Android: **Compose UI Test** + **Maestro** (E2E flows); Web: **Playwright** | Smoke & critical journey tests |
| DevOps / DX | Docker Compose (Dev), Multi-stage Dockerfile, Env validation, Makefile/Taskfile | Hot-reload, seed data Talaud, healthchecks |

---

## 3. Arsitektur Sistem & Struktur Monorepo

```text
taxi-talaud/
├── api-go/                     # Golang backend (Clean Architecture)
│   ├── cmd/server/
│   ├── internal/
│   │   ├── config/             # pembacaan & validasi env
│   │   ├── domain/             # entitas + port (interface repositori)
│   │   ├── httpapi/            # handler HTTP, router, DTO
│   │   ├── realtime/           # hub WebSocket
│   │   ├── platform/           # httpx, logger, middleware, postgres, redisx
│   │   └── service/            # admin, auth, dispatch, drivers, geofence, payment, routing, trips
│   ├── docs/                   # openapi.yaml (di-embed ke server)
│   └── migrations/
├── client/                     # 1 aplikasi Kotlin Jetpack Compose (Penumpang + Driver)
│   ├── app/
│   └── maestro/                # E2E UI test flows (.yaml)
├── admin-taxitalaud/           # Nuxt + Nuxt UI admin dashboard
│   ├── app/
│   └── tests/                  # Vitest + Playwright
├── docs/                       # runbook deploy
├── infra/
│   ├── compose/
│   │   ├── docker-compose.dev.yml
│   │   └── docker-compose.prod.yml
│   └── seed/                   # Seed POI & geofence Kepulauan Talaud
├── Makefile
└── taxi_talaud_mvp_specification.md
```

---

## 4. Fitur Inti MVP (Scope Lock)

### 4.1 Geofence Kepulauan Talaud (Wajib)
- Validasi koordinat `(lat, lng)` di **setiap** endpoint pemesanan, update lokasi driver, dan registrasi zona.
- Jika di luar Talaud: return `422 Unprocessable Entity` dengan kode `OUTSIDE_TALAUD_GEOFENCE`.
- Catatan konektivitas pulau: desain API **idempotent** (mendukung `Idempotency-Key` header) dan toleran terhadap latency/putus-nyambung sinyal antar-pulau.

### 4.2 Auth & Multi-Role (1 App)
- Login via OTP/Phone atau Email+Password (JWT Access + Refresh Token).
- Token memuat `user_id`, `roles: ["PASSENGER", "DRIVER"]`, `active_role`.
- Endpoint `POST /api/v1/auth/switch-role` untuk berpindah mode di aplikasi (driver harus berstatus `APPROVED`).

### 4.3 Dispatch & Live Tracking (Redis)
- Driver online menyimpan koordinat ke Redis Geo (`drivers:geo:online`) + TTL heartbeat (`driver:meta:{id}`).
- Saat penumpang membuat trip:
  1. Validasi geofence jemput & tujuan.
  2. Hitung estimasi jarak & tarif (base fare + per km + minimum fare).
  3. Cari driver terdekat dalam radius (mis. 5–15 km) menggunakan Redis Geo.
  4. Kirim offer berbatas waktu (lock di Redis `SET NX EX`) ke kandidat driver.
  5. Broadcast update status trip via WebSocket.

### 4.4 Siklus Hidup Trip
`REQUESTED` -> `DRIVER_ASSIGNED` -> `DRIVER_ARRIVING` -> `IN_PROGRESS` -> `COMPLETED` (atau `CANCELLED`).

### 4.5 Admin Web (Nuxt + Nuxt UI)
- Dashboard KPI (trip hari ini, driver online, completion rate).
- Daftar driver (Approve / Suspend / Reject dokumen).
- Monitoring trip aktif & filter wilayah/pulau.
- Konfigurasi tarif & batas geofence Talaud.

---

## 5. Kontrak API & Dokumentasi Scalar

- **OpenAPI 3.1** disimpan di `api-go/docs/openapi.yaml` (di-embed ke server via `embed.go`).
- **Scalar UI** disajikan oleh Golang server pada `GET /docs` (non-prod terbuka; di prod bisa diproteksi basic auth/VPN).
- **Endpoint Utama:**
  - `GET /healthz` & `GET /readyz`
  - `POST /api/v1/auth/login`, `POST /api/v1/auth/refresh`, `POST /api/v1/auth/switch-role`
  - `GET /api/v1/geofence/talaud`
  - `POST /api/v1/trips` (Header: `Idempotency-Key`)
  - `GET /api/v1/trips/{id}`
  - `POST /api/v1/trips/{id}/cancel`
  - `POST /api/v1/driver/status` (`ONLINE` / `OFFLINE`)
  - `POST /api/v1/driver/location` (validasi geofence + Redis Geo)
  - `POST /api/v1/driver/offers/{tripId}/accept` & `reject`
  - `POST /api/v1/trips/{id}/status`
  - `GET /api/v1/admin/drivers`, `POST /api/v1/admin/drivers/{id}/verify`
  - `GET /api/v1/admin/pricing`, `PUT /api/v1/admin/pricing`
  - `WS /api/v1/ws` (auth token via query/header)

---

## 6. Developer Experience (Dev & Prod Nyaman)

### 6.1 Environment Variables & Fail-Fast Config
- Gunakan `.env.example` di root dan tiap app.
- Backend wajib validasi env saat startup (fail-fast jika `JWT_SECRET`, `DB_DSN`, atau `REDIS_ADDR` kosong).
- Pisahkan jelas `APP_ENV=development|staging|production`.

### 6.2 Local Dev (`docker-compose.dev.yml`)
- Menjalankan PostgreSQL+PostGIS, Redis, migrasi otomatis, seed data Talaud (Melonguane, Lirung, Beo, dll.), dan hot-reload API.
- `make dev` untuk menyalakan stack; `make seed` untuk reset data uji.

### 6.3 Production (`docker-compose.prod.yml` / Container)
- Multi-stage build (image kecil, non-root user).
- Resource limits, restart policy, structured JSON logging, readiness probe.
- TLS termination di reverse proxy (Caddy/Nginx/Traefik), CORS ketat untuk domain Admin Nuxt.

---

## 7. Strategi Testing (Unit + UI Testing)

### 7.1 Unit Testing
- **Golang:**
  - Geofence Talaud (titik di dalam pulau vs di laut lepas/luar Talaud).
  - Kalkulasi tarif & idempotency.
  - Dispatch lock & state transition trip (menggunakan `miniredis` + mock repo).
- **Kotlin (Compose):**
  - ViewModel state machine (Passenger booking flow, Driver online/offer flow, Role switch).
  - Repository mapping & error handling (`OUTSIDE_TALAUD_GEOFENCE`).
- **Nuxt:**
  - Utility format tarif/koordinat & auth guard store (`Vitest`).

### 7.2 UI Testing
- **Android Compose UI Test:** render komponen utama, toggle role, validasi form error.
- **Maestro (E2E):** skenario `01_passenger_book_talaud.yaml`, `02_driver_accept_complete.yaml`, `03_outside_geofence_blocked.yaml`.
- **Playwright (Admin Nuxt):** login admin, approve driver, update tarif, cek `/docs` (Scalar) dapat diakses.

---

## 8. Urutan Eksekusi untuk AI Agent (Prompt Roadmap)

1. **Step 1 — Infra & DB:** Setup monorepo, `Makefile`, `docker-compose.dev.yml`, PostGIS geofence Talaud + seed POI.
2. **Step 2 — Golang Core + Scalar:** Auth + RBAC, geofence middleware, Redis Geo driver tracking, trips state machine, OpenAPI + Scalar `/docs`, unit tests.
3. **Step 3 — Android Compose App:** Auth & role switcher, Passenger map/booking screen, Driver radar/offer/trip screen, WebSocket client, Compose tests + Maestro flows.
4. **Step 4 — Admin Nuxt + Nuxt UI:** Auth, driver verification table, pricing & geofence settings, live trips monitor, Vitest + Playwright.
5. **Step 5 — Prod Hardening:** `docker-compose.prod.yml`, CI pipeline (lint, unit test, build, E2E smoke), runbook deploy.