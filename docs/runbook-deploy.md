# Runbook Deploy — Taxi Talaud

Panduan operasional untuk men-deploy dan merawat stack produksi Taxi Talaud
(API Go + Admin Nuxt + PostgreSQL/PostGIS + Redis + Caddy).

---

## 1. Arsitektur Produksi

Stack dijalankan dengan `infra/compose/docker-compose.prod.yml`:

| Service | Image / Build | Port internal | Peran |
| --- | --- | --- | --- |
| `db` | `postgis/postgis:16-3.4` | 5432 | Basis data + geometri geofence |
| `redis` | `redis:7-alpine` | 6379 | Redis Geo (driver), lock dispatch, rate limit |
| `api` | `api-go/Dockerfile` (`target: prod`) | 8080 | API Go + WebSocket + Scalar `/docs` |
| `admin` | `admin-taxitalaud/Dockerfile` (`target: prod`) | 3000 | Panel admin Nuxt (Nitro) |
| `caddy` | `caddy:2-alpine` | 80, 443 | TLS otomatis + reverse proxy |

Hanya `caddy` yang mempublikasikan port ke host. `db`, `redis`, `api`, dan
`admin` hanya dapat diakses dari jaringan internal `talaud`.

Routing Caddy:
- `${DOMAIN}` → `api:8080`
- `${ADMIN_DOMAIN}` → `admin:3000`

---

## 2. Prasyarat

- Docker Engine + Docker Compose v2 (`docker compose version`).
- Dua nama domain yang menunjuk ke IP server: satu untuk API, satu untuk admin.
- Port 80 dan 443 terbuka (untuk penerbitan sertifikat Let's Encrypt).

---

## 3. Konfigurasi `.env`

Salin contoh lalu sesuaikan:

```bash
cp .env.example .env
```

Variabel **wajib** diisi untuk produksi:

```env
APP_ENV=production
LOG_LEVEL=info

# Rahasia — buat dengan `openssl rand -hex 32`
JWT_SECRET=<nilai-acak-panjang>

# Kredensial Postgres container (dipakai service `db` dan dirangkai ke DB_DSN)
POSTGRES_USER=talaud
POSTGRES_PASSWORD=<kata-sandi-kuat>
POSTGRES_DB=talaud
DB_DSN=postgres://talaud:<kata-sandi-kuat>@db:5432/talaud?sslmode=disable
REDIS_ADDR=redis:6379

# Domain & TLS
DOMAIN=api.taxi-talaud.example.com
ADMIN_DOMAIN=admin.taxi-talaud.example.com
ACME_EMAIL=ops@taxi-talaud.example.com

# Wajib memuat origin admin agar CORS mengizinkan panel memanggil API
CORS_ALLOWED_ORIGINS=https://admin.taxi-talaud.example.com

# Batas request per menit per klien (anti-DDoS) dan batas ketat endpoint
# autentikasi per alamat IP (anti brute force).
RATE_LIMIT_PER_MINUTE=240
AUTH_RATE_LIMIT_PER_MINUTE=10

# Dokumentasi API (opsional: lindungi dengan basic auth di produksi)
DOCS_ENABLED=true
DOCS_BASIC_USER=<user>
DOCS_BASIC_PASS=<pass>

# Bootstrap akun ADMIN pertama (opsional, idempoten) — lihat bagian 3.1
ADMIN_EMAIL=admin@taxi-talaud.example.com
ADMIN_PASSWORD=<kata-sandi-kuat-min-8-karakter>
ADMIN_PHONE=+6281100000000
ADMIN_NAME=Administrator
```

> API memvalidasi env saat startup (fail-fast). Jika `JWT_SECRET`, `DB_DSN`,
> atau `REDIS_ADDR` kosong, container `api` akan berhenti dengan log jelas.

### 3.1 Bootstrap akun ADMIN pertama

Pada deploy baru tabel `users` masih kosong sehingga panel admin belum dapat
login. Isi `ADMIN_EMAIL` dan `ADMIN_PASSWORD` di `.env` (min. 8 karakter); saat
container `api` start, server membuat akun ADMIN tersebut **hanya bila email
belum terdaftar** — bersifat idempoten, jadi aman untuk restart berulang.

### 3.2 Perlindungan anti-DDoS & brute force

Seluruh `/api/v1` dibatasi lajunya lewat Redis (kunci per akun, atau per IP bila
belum login) dengan `RATE_LIMIT_PER_MINUTE`. Endpoint autentikasi
(`/auth/login`, `/auth/refresh`, `/auth/otp/verify`) memakai keranjang terpisah
yang lebih ketat, `AUTH_RATE_LIMIT_PER_MINUTE` per alamat IP, agar kata sandi
atau OTP tidak bisa ditebak berulang kali. Permintaan yang melebihi kuota
dijawab `429 Too Many Requests` beserta header `Retry-After`, `X-RateLimit-Limit`,
dan `X-RateLimit-Remaining`.

Perlindungan lain yang sudah aktif di server: batas ukuran body, header keamanan
(`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`), batas waktu
baca/tulis HTTP (anti slowloris), serta CORS berbasis allowlist. Seluruh query
database memakai parameter terikat (tidak ada nilai pengguna yang dirangkai ke
teks SQL), sehingga aman terhadap SQL injection.

```bash
# .env
ADMIN_EMAIL=admin@taxi-talaud.example.com
ADMIN_PASSWORD=<kata-sandi-kuat>
```

Verifikasi dari log `api` (baris muncul sekali saat pembuatan):

```bash
docker compose --env-file .env -f infra/compose/docker-compose.prod.yml logs api | grep -i admin
# level=INFO msg="akun admin awal dibuat" email=admin@...
# atau, bila sudah ada: msg="bootstrap admin dilewati: akun sudah ada"
```

> **Setelah** akun dibuat dan Anda mengganti kata sandinya melalui panel,
> **kosongkan** `ADMIN_EMAIL`/`ADMIN_PASSWORD` di `.env` lalu restart `api` agar
> kredensial tidak lagi tersimpan sebagai variabel lingkungan.

---

## 4. Deploy Pertama

```bash
# 1. Build & jalankan seluruh stack
make prod-up           # = docker compose --env-file .env -f infra/compose/docker-compose.prod.yml up -d --build

# 2. Pantau log hingga semua service sehat
make prod-logs

# 3. Cek status container
make prod-ps
```

Migrasi basis data dijalankan **otomatis** oleh container `api` saat startup
(`postgres.Migrate`) dan bersifat idempoten — berkas `*.up.sql` yang sudah
diterapkan tidak dijalankan ulang.

---

## 5. Verifikasi Pasca-Deploy

```bash
curl -fsS https://api.taxi-talaud.example.com/healthz   # 200, status: ok|degraded
curl -fsS https://api.taxi-talaud.example.com/readyz    # status: ready + checks postgres/redis
curl -fsSI https://admin.taxi-talaud.example.com/       # HTTP/2 200
```

`/healthz` (juga `/`) selalu membalas **200** agar healthcheck container tidak
membunuh proses saat dependensi terganggu; kondisinya ditandai
`status: "degraded"` beserta `checks.postgres`/`checks.redis`. Pemeriksaan ketat
ada di `/readyz`: ia membalas **503** `degraded` bila `postgres` atau `redis`
tidak `ok`. Periksa `make prod-logs` untuk detail.

Dokumentasi API (Scalar): `https://api.taxi-talaud.example.com/docs`.

---

## 6. Rilis Baru (Update)

### 6.1 Memakai image hasil CD (disarankan)

GitHub Actions membangun image `api` dan `admin` lalu mempublikasikannya ke GHCR
setiap kali tag versi didorong (`git tag v1.0.0 && git push --tags`). Image yang
sudah teruji di CI itu bisa dipakai apa adanya di server — server tidak perlu
membangun apa pun:

```bash
# 1. Setel tag image pada .env
API_IMAGE=ghcr.io/<owner>/<repo>/api:v1.0.0
ADMIN_IMAGE=ghcr.io/<owner>/<repo>/admin:v1.0.0

# 2. Tarik image lalu jalankan (compose hanya menukar service yang berubah)
make prod-pull         # = docker compose ... pull && docker compose ... up -d --no-build
```

> Jika paket GHCR bersifat privat, login lebih dulu:
> `echo "$GHCR_TOKEN" | docker login ghcr.io -u <user> --password-stdin`
> (token cukup ber-scope `read:packages`).

### 6.2 Membangun di server

Bila ingin membangun sendiri di server (mis. tanpa akses registry), kosongkan
`API_IMAGE` dan `ADMIN_IMAGE` pada `.env`:

```bash
git pull --ff-only
make prod-up           # rebuild image lalu restart service yang berubah
```

Compose hanya membuat ulang container yang image-nya berubah. Migrasi baru
diterapkan otomatis saat `api` restart.

---

## 7. Rollback

Dengan image GHCR, rollback cukup menunjuk kembali ke tag stabil — tanpa build:

```bash
API_IMAGE=ghcr.io/<owner>/<repo>/api:v1.0.0
ADMIN_IMAGE=ghcr.io/<owner>/<repo>/admin:v1.0.0
make prod-pull
```

Bila membangun di server:

```bash
# Kembali ke commit stabil sebelumnya, lalu bangun ulang.
git checkout <tag-atau-commit-stabil>
make prod-up
```

Catatan: rollback kode **tidak** otomatis mengembalikan skema basis data.
Bila rilis memuat migrasi yang tidak kompatibel mundur, pulihkan dari backup
(bagian 8).

---

## 8. Backup & Restore

Backup logis harian (contoh, jalankan lewat cron):

```bash
docker compose --env-file .env -f infra/compose/docker-compose.prod.yml \
  exec -T db pg_dump -U "${POSTGRES_USER:-talaud}" "${POSTGRES_DB:-talaud}" \
  | gzip > backup-$(date +%F).sql.gz
```

Restore:

```bash
gunzip -c backup-2026-01-01.sql.gz | \
  docker compose --env-file .env -f infra/compose/docker-compose.prod.yml \
  exec -T db psql -U "${POSTGRES_USER:-talaud}" -d "${POSTGRES_DB:-talaud}"
```

Volume persisten: `pgdata`, `redisdata`, `caddydata` (sertifikat TLS).

---

## 9. Log & Monitoring

- Semua service memakai driver `json-file` dengan batas `max-size=10m`,
  `max-file=5` agar disk tidak penuh.
- Ikuti log: `make prod-logs` (atau `docker compose ... logs -f <service>`).
- API menulis log JSON terstruktur; gunakan `jq` untuk memfilter level:

  ```bash
  docker compose --env-file .env -f infra/compose/docker-compose.prod.yml logs -f api | jq 'select(.level=="ERROR")'
  ```

- Healthcheck container: `api` (`wget /healthz`), `admin` (`wget /`),
  `db` (`pg_isready`), `redis` (`redis-cli ping`).

---

## 10. Troubleshooting

| Gejala | Kemungkinan penyebab | Tindakan |
| --- | --- | --- |
| `api` restart berulang | env wajib kosong / DB belum siap | Cek `make prod-logs`; pastikan `JWT_SECRET`, `DB_DSN`, `REDIS_ADDR` terisi |
| `/readyz` → `degraded` | Postgres atau Redis tidak terjangkau | `make prod-ps`; cek healthcheck `db`/`redis` |
| Panel admin gagal memanggil API | CORS belum memuat origin admin | Tambahkan `https://${ADMIN_DOMAIN}` ke `CORS_ALLOWED_ORIGINS`, restart `api` |
| Panel admin tidak bisa login pada deploy baru | Belum ada akun (tabel `users` kosong) | Isi `ADMIN_EMAIL` & `ADMIN_PASSWORD` di `.env`, lalu `make prod-up` — akun dibuat otomatis (bagian 3.1) |
| Sertifikat TLS tidak terbit | DNS belum mengarah / port 443 tertutup | Verifikasi DNS `DOMAIN` & `ADMIN_DOMAIN`; cek log `caddy` |
| Pemesanan ditolak 422 | Koordinat di luar geofence Talaud | Periksa batas via menu **Geofence** di admin |

---

## 11. Integrasi Berkelanjutan (CI)

`.github/workflows/ci.yml` berjalan pada setiap push ke `master` dan pull request
(job berat emulator hanya pada `workflow_dispatch`/`schedule`):

| Job | Isi |
| --- | --- |
| `api-go` | `go vet`, `go test` + gerbang cakupan (min. 4%), `go build` |
| `android-app` | `testDebugUnitTest`, `assembleDebug` + unggah artefak APK |
| `admin-nuxt` | `pnpm lint`, `typecheck`, `test:coverage` (gerbang Vitest), `build` |
| `e2e-smoke` | Playwright smoke akses panel admin (tanpa backend) |
| `e2e-admin` | Playwright penuh: Postgres/PostGIS + Redis, migrasi, seed, API Go |
| `android-instrumented` | Compose UI Test di emulator (dispatch/schedule) |
| `android-maestro` | E2E Maestro di emulator (dispatch/schedule, `continue-on-error`) |

Jalankan pemeriksaan yang sama secara lokal:

```bash
make lint-api test-api          # API Go
make lint-admin test-admin      # Admin Nuxt
cd admin-taxitalaud && pnpm test:e2e tests/e2e/access.spec.ts
```

---

## 12. Pengiriman Berkelanjutan (CD)

`.github/workflows/cd.yml` **membangun image di GitHub Actions** lalu
mempublikasikannya ke GitHub Container Registry (GHCR).

- **Pemicu:** push ke `master` (tag `latest`, `master`, `sha-<pendek>`) atau tag
  versi (tag semver + `latest`). Dapat juga dijalankan manual dari tab Actions.

  ```bash
  git tag v1.0.0
  git push --tags
  ```

- **Hasil:** `ghcr.io/<owner>/<repo>/api` dan `ghcr.io/<owner>/<repo>/admin`
  (`<owner>/<repo>` = nama repositori, ikut huruf kecil).
  - Dari push `master`: tag `latest`, `master`, `sha-<pendek>`.
  - Dari tag versi: tag `1.0.0`, `1.0`, dan `latest`.
- **Deploy:** server menarik image tersebut (bagian 6.1), atau Coolify menariknya
  otomatis (bagian 13).
- Otentikasi memakai `GITHUB_TOKEN` bawaan Actions; tidak ada secret tambahan
  yang perlu disiapkan untuk mem-push.

---

## 13. Deploy di Coolify (hemat CPU)

Coolify dapat dipakai sebagai platform deploy, tetapi **jangan biarkan Coolify
membangun image** — `go build` dan terutama `nuxt build` sangat rakus CPU/RAM
dan akan membebani server. Strategi yang dipakai: **image dibangun di GitHub
Actions, Coolify hanya menarik lalu menjalankan**.

Berkas khusus Coolify: `infra/compose/docker-compose.coolify.yml`. Perbedaan
dengan `docker-compose.prod.yml`:

- tanpa `build:` — semua service memakai `image:` (Coolify hanya `pull`);
- tanpa service `caddy` — TLS + reverse proxy ditangani Traefik milik Coolify;
- tanpa `env_file` — variabel disuntik Coolify dari UI.

### 13.1 Prasyarat

- Image `api` dan `admin` tersedia di GHCR. `.github/workflows/cd.yml` otomatis
  membangun & mem-push-nya pada push ke `master` dan pada tag versi `v*` (bagian 12).
- Server Coolify dapat membaca paket GHCR:
  - **Publik:** biarkan paket GHCR publik; atau
  - **Privat:** buat classic PAT ber-scope `read:packages`, lalu sekali di server:
    `echo "$GHCR_PAT" | docker login ghcr.io -u <user> --password-stdin`.

### 13.2 Membuat resource

1. **+ New Resource → Docker Compose**, sumber repositori Git ini
   (branch `master`).
2. **Base Directory**: `/`
3. **Docker Compose Location**: `/infra/compose/docker-compose.coolify.yml`
4. Build Pack: **Docker Compose**
5. Deploy — Coolify hanya menarik image (tidak ada build).

> **Penting:** jangan memilih **Application** dengan build pack **Dockerfile**,
> **Nixpacks**, atau **Railpack** — ketiganya membangun image di server Coolify
> (berat). File compose ini sengaja hanya memakai `image:` tanpa `build:` sehingga
> Coolify tidak mungkin membangun apa pun; semua build terjadi di GitHub Actions.

> Stack ini **tidak** memakai database terkelola Coolify karena Talaud butuh
> ekstensi **PostGIS**; service `db` memakai image `postgis/postgis`.

### 13.3 Variabel lingkungan

**Tidak ada variabel wajib** — compose sudah punya default yang aman, jadi cukup
Deploy. Sesuaikan hanya bila perlu lewat **Environment Variables**:

| Variabel | Default | Keterangan |
| --- | --- | --- |
| `API_IMAGE` | `ghcr.io/wildan190/taxitalaud/api:latest` | image API; isi untuk pin tag/digest lain |
| `ADMIN_IMAGE` | `ghcr.io/wildan190/taxitalaud/admin:latest` | image admin |
| `JWT_SECRET` | dibuat Coolify (`SERVICE_HEX_64_JWT`) | kunci JWT; isi untuk memakai nilai sendiri |
| `POSTGRES_DB` | `talaud` | nama basis data |
| `CORS_ALLOWED_ORIGINS` | URL admin dari Coolify | origin yang diizinkan. **Set eksplisit tanpa port** (mis. `https://admin.contoh.id`); default `SERVICE_URL_ADMIN_3000` memuat `:3000` sehingga origin peramban (tanpa port) ditolak |
| `NUXT_PUBLIC_API_BASE` | URL API dari Coolify | alamat API yang dipanggil panel. **Set eksplisit tanpa port** (mis. `https://api.contoh.id`); default `SERVICE_URL_API_8080` memuat `:8080` yang tak dapat diakses peramban (gejala: "Terjadi kesalahan saat menghubungi server.") |
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` | kosong | bootstrap akun admin pertama |
| `MIDTRANS_*` | kosong | kredensial Midtrans cadangan |

Variabel **dibuat otomatis oleh Coolify** (jangan diisi manual):
`SERVICE_USER_POSTGRES`, `SERVICE_PASSWORD_POSTGRES` (kredensial Postgres),
`SERVICE_HEX_64_JWT` (kunci JWT), `SERVICE_URL_API_8080` &
`SERVICE_URL_ADMIN_3000` (domain).

> **Penting soal interpolasi:** hindari `${VARIABLE:?}` di compose ini. Coolify
> menjalankan `docker compose build`/`pull` dengan `build-time.env` yang hanya
> memuat variabel build-time; variabel runtime yang ditandai wajib akan membuat
> deploy gagal dengan `required variable ... is missing a value`. Gunakan
> `${VARIABLE:-default}` alih-alih `${VARIABLE:?}`.

### 13.4 Domain

Variabel `SERVICE_URL_API_8080` dan `SERVICE_URL_ADMIN_3000` membuat Coolify
menyiapkan routing Traefik otomatis. Setel domainnya di resource (menu Domains)
dan arahkan DNS-nya ke server Coolify. Tidak perlu Caddy.

- **API (produksi):** `api-taxitalaud.phoenixtech.web.id` — port internal `8080`.
  Domain ini harus **sama** dengan basis URL aplikasi mobile versi rilis
  (`API_BASE_URL` di `client/app/build.gradle.kts`, default
  `https://api-taxitalaud.phoenixtech.web.id/`).
- **Admin:** domain pilihan Anda, mis. `admin-taxitalaud.phoenixtech.web.id` —
  port internal `3000`.

### 13.5 Auto-deploy setelah rilis

Agar setiap push ke `master` ter-deploy otomatis tanpa build di server, tambahkan
dua **GitHub Actions secrets**:

- `COOLIFY_DEPLOY_WEBHOOK` — URL "Deploy Webhook" resource Coolify
  (Coolify → resource → Webhooks).
- `COOLIFY_TOKEN` — API token Coolify (Keys & Tokens) dengan izin deploy.

Job `notify-coolify` pada `cd.yml` memanggil webhook itu setelah image selesai
di-push; Coolify melakukan `pull` + restart saja. Bila secret belum diisi,
langkah ini dilewati otomatis (tidak menggagalkan workflow).

### 13.6 Kenapa hemat CPU

- Tidak ada langkah build di Coolify: `go build`/`nuxt build` berjalan di runner
  GitHub, bukan di server.
- `db`, `redis`, `api`, `admin` memakai image jadi — Coolify hanya `pull`.
- Batas CPU/memori tiap service disetel di compose (`deploy.resources.limits`).
- Log dibatasi (`max-size`/`max-file`) agar disk tidak penuh.
- Tidak menjalankan Caddy tambahan — Traefik Coolify yang sudah ada dipakai ulang.

### 13.7 Migrasi & data

- Migrasi basis data tetap otomatis dijalankan container `api` saat startup
  (idempoten), sama seperti mode Caddy (bagian 4).
- Volume `pgdata` dan `redisdata` dikelola Coolify dan bertahan antar-deploy.

---

## 14. Rilis aplikasi Android (APK per ABI)

APK rilis dibangun **di GitHub Actions** (bukan di mesin lokal/server),
ditandatangani keystore rilis, lalu dipecah **per ABI** menjadi tiga berkas:
`arm64-v8a`, `armeabi-v7a`, dan `x86_64` (tanpa APK universal).

- **Konfigurasi build:** `client/app/build.gradle.kts`
  - `signingConfigs.release` diaktifkan otomatis bila keempat variabel
    lingkungan keystore tersedia; bila tidak, APK dibangun tanpa tanda tangan;
  - `splits.abi` yang memecah APK per ABI.
- **Workflow:** `.github/workflows/android-release.yml`

### 14.1 Membuat keystore rilis (sekali saja)

```bash
keytool -genkeypair -v \
  -keystore release-keystore.jks \
  -alias taxitalaud \
  -keyalg RSA -keysize 2048 -validity 10000 \
  -storepass '<PASSWORD_KEYSTORE>' -keypass '<PASSWORD_KEY>'
```

Simpan berkas `.jks` dan password-nya di tempat aman. **Jangan** di-commit —
`client/.gitignore` sudah mengecualikan `*.jks`/`*.keystore`. Kehilangan
keystore membuat aplikasi tidak bisa diperbarui di Play Store.

### 14.2 Mengisi secret GitHub

Settings → Secrets and variables → Actions → **New repository secret**:

| Secret | Isi |
| --- | --- |
| `ANDROID_KEYSTORE_BASE64` | `base64 -w0 release-keystore.jks` (macOS: `base64 -i release-keystore.jks \| tr -d '\n'`) |
| `ANDROID_KEYSTORE_PASSWORD` | password keystore |
| `ANDROID_KEY_ALIAS` | alias kunci, mis. `taxitalaud` |
| `ANDROID_KEY_PASSWORD` | password kunci |

### 14.3 Menjalankan rilis

```bash
git tag v1.0.0
git push origin v1.0.0
```

Workflow menjalankan `:app:assembleRelease`, mengunggah APK per ABI sebagai
artefak, dan — khusus push tag — melampirkan berkas ke **GitHub Release**:

- `app-arm64-v8a-release.apk` — mayoritas perangkat modern
- `app-armeabi-v7a-release.apk` — perangkat 32-bit
- `app-x86_64-release.apk` — emulator

Build manual tanpa membuat Release: tab Actions → *Release Android (per ABI)* →
**Run workflow**.

### 14.4 Versi & basis URL

- `versionCode`/`versionName` ada di `client/app/build.gradle.kts`
  (`defaultConfig`) — **naikkan `versionCode` setiap rilis**.
- APK rilis menunjuk ke `https://api-taxitalaud.phoenixtech.web.id/`
  (`BuildConfig.API_BASE_URL`) dan dapat ditimpa saat build:
  `./gradlew :app:assembleRelease -PapiBaseUrl=https://alamat-lain/`.
- Bila secret keystore belum diisi, workflow tetap berjalan tetapi APK
  **tanpa tanda tangan** (hanya untuk uji coba, jangan dibagikan).
