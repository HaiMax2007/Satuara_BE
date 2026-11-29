# SATUARA · Backend (Go)

API untuk **SATUARA** (*Satu Pintu, Setiap Suara Berarti*): pelaporan & pendampingan kasus kekerasan seksual di
Universitas Brawijaya. Go 1.27 · Fiber v3 · PostgreSQL 18 · GORM · Docker.

> **Prototipe.** Login memakai **akun Google UB** (OAuth 2.0 / OpenID Connect, hanya email `…ub.ac.id`).
> Untuk demo tanpa akun UB tersedia halaman **akun demo** berlabel SIMULASI; data demo bersifat fiktif.
> SATUARA melengkapi ULTKSP/ULKT, bukan menggantikannya.

## Menjalankan (development)

```bash
cp .env.example .env              # isi DB_USER, DB_PASSWORD, kunci (lihat komentar), API_KEYS
docker compose -f compose.dev.yaml up --build -d --wait
curl http://localhost:4010/api/health      # {"status":"ok","versions":["v1"]}
```

| Layanan | Alamat |
|---|---|
| API (hot reload/air) | http://localhost:4010 |
| PostgreSQL | localhost:5410 |
| pgAdmin | http://localhost:8090 |

Di development, data demo diisi otomatis dan halaman **akun demo** aktif di
`http://localhost:3000/api/v1/auth/demo` (lewat proxy FE) dengan tombol:

| Peran | Email (fiktif) |
|---|---|
| Mahasiswa (pemilik SAT-0012) | `mahasiswa.demo@student.ub.ac.id` |
| Konselor (Dewi, ULKT FILKOM) | `dewi.anggraini@ub.ac.id` |
| Admin unit | `admin.demo@ub.ac.id` (admin hanya lewat halaman demo) |

Khusus development, halaman demo juga punya kolom email bebas (dipakai E2E). Konselor demo lain:
`nama.belakang@ub.ac.id` (mis. `bima.santoso@ub.ac.id`).
Bila `SMTP_HOST` kosong, email (termasuk **link saksi**) dicetak ke log: `docker compose -f compose.dev.yaml logs api`.
Tautan saksi demo: `http://localhost:3000/saksi/demo-saksi-sat-0012`.

## Arsitektur

Struktur mengikuti SGEInventory_BE: satu file per entity/fitur di setiap lapisan.

```
cmd/app/main.go                    entry point (config → DB → migrate/seed → server)
domain/
  entity/<entity>.go               tabel GORM + aturan bisnis datanya (mis. Case.NearDeadline, Witness.LinkStatus)
  enums/<topik>.go                 nilai tetap (peran, tahap, urgensi, status slot, ...)
  errx/<fitur>_errx.go             error bisnis → status HTTP + {error:{code,message,fields}}
  dto/<fitur>_dto.go               bentuk JSON (= types.ts FE) + NewX(entity) + Validate() request
  contracts/<entity>_repository.go interface repository, satu per entity
  contracts/<fitur>_service.go     interface service, satu per fitur
internal/
  app/<fitur>/                     service.go (aturan bisnis) · handler.go (HTTP) · routes.go (RegisterRoutes)
                                   auth, faculty, counselor, report, cases, chat, witness,
                                   ticket, schedule, settings, auditlog, admin, evidence
  infra/repository/<entity>_repository.go   implementasi GORM, satu per entity
  infra/database                   postgres, migrate, seed (fakultas), seed_demo (data SIMULASI)
  infra/storage                    local_storage, cloudinary_storage
  infra/mailer                     log_mailer, smtp_mailer
  middlewares                      error handler, API key, device key, rate limit, sesi & peran, versi
  server/server.go                 rakit repository → service → handler (dipakai main & integration test)
  server/routes.go                 grup /api/<versi> + panggil RegisterRoutes tiap fitur
pkg/                               crypto, device, signedurl, validator, optional, response, useragent
helpers/dates                      tanggal WIB & label Bahasa Indonesia
tests/unit, tests/integration
```

Alur satu request: `routes.go` → middleware (API key → device → rate limit → sesi → peran) → `handler.go`
(bind + `Validate()`) → `service.go` (lewat interface `contracts.XService`) → repository (lewat interface
`contracts.XRepository`) → PostgreSQL. Service tidak pernah meng-import `internal/infra`.

**Menambah fitur baru** (urutan dari dalam ke luar): `domain/entity/x.go` → tambahkan ke `database.Migrate` →
`domain/errx/x_errx.go` → `domain/dto/x_dto.go` → `domain/contracts/x_repository.go` & `x_service.go` →
`internal/infra/repository/x_repository.go` → `internal/app/x/{service,handler,routes}.go` → rakit di
`internal/server/server.go` → panggil `x.RegisterRoutes` di `registerV1` (`internal/server/routes.go`) → tabel endpoint README.

## Login dengan Google (OAuth 2.0 / OpenID Connect)

```
FE "Masuk dengan Google"
  → GET /api/v1/auth/oauth/login?next=/lapor        (lewat proxy FE, cookie di domain FE)
      BE buat state + nonce + PKCE verifier acak → cookie satuara_oauth (terenkripsi, 10 menit, terikat perangkat)
  → 302 ke Google (scope openid email profile, code_challenge S256, nonce, prompt=select_account)
  → pengguna memilih akun Google UB
  → GET {FE}/api/v1/auth/oauth/callback?code&state
      BE cek cookie flow (state cocok, perangkat sama, belum kedaluwarsa) → tukar code + verifier ke Google
      → verifikasi ID token (tanda tangan Google, issuer, audience, exp, nonce) → email_verified
      → domain ub.ac.id / *.ub.ac.id → peran → sesi (cookie satuara_session) → cookie flow dihapus
  → 302 ke FE: konselor /konselor, admin /admin, mahasiswa next
     gagal → {FE}/login?error=<kode>
```

**Peran:** email di `ADMIN_EMAILS` → admin; email akun konselor → konselor (status `diundang` jadi `aktif` saat
login pertama, `nonaktif` ditolak); email `…ub.ac.id` lain (termasuk staf/dosen) → mahasiswa (pelapor).

**Kode error** (`/login?error=`, ditampilkan `src/app/login/page.tsx` FE): `domain_not_allowed`,
`email_not_verified`, `access_denied`, `account_inactive`, `session_expired`, `oauth_failed`,
`oauth_unavailable` (development tanpa `GOOGLE_CLIENT_ID`).

**Menyiapkan Google Cloud (sekali):**
1. [console.cloud.google.com](https://console.cloud.google.com) → buat project → **APIs & Services → OAuth consent
   screen**: User type *External*, scope `openid`, `email`, `profile` (non-sensitif, tanpa verifikasi Google).
   Selama status *Testing* hanya akun yang didaftarkan di **Test users** yang bisa login: tambahkan akun tim,
   atau klik **Publish app** sebelum lomba.
2. **Credentials → Create credentials → OAuth client ID → Web application**. Authorized redirect URIs:
   `http://localhost:3000/api/v1/auth/oauth/callback` dan `https://<domain-FE>/api/v1/auth/oauth/callback`.
3. Isi `GOOGLE_CLIENT_ID` & `GOOGLE_CLIENT_SECRET` di `.env` (production: secret `ENV_PROD`), restart API.
4. Daftarkan email UB-mu di `ADMIN_EMAILS` untuk mencoba alur admin → tambah konselor sungguhan.

> Catatan: admin Google Workspace UB bisa membatasi aplikasi pihak ketiga untuk akun mahasiswa. Coba login dengan
> akun `@student.ub.ac.id` sedini mungkin; bila diblokir, akun `@ub.ac.id` dan halaman akun demo tetap bisa dipakai.

## Keamanan & privasi (PRD N1)

- **Enkripsi saat disimpan:** isi laporan, data & tanda tangan saksi, pesan chat, nama file, **isi file bukti**,
  dan email konselor dienkripsi AES-256-GCM (`ENCRYPTION_KEY`). File bukti dienkripsi sebelum dikirim ke Cloudinary.
- **Email login** hanya disimpan sebagai HMAC-SHA256 (`EMAIL_HMAC_KEY`); nama tidak disimpan, hanya inisial.
- **Sesi:** cookie `satuara_session` (httpOnly, SameSite=Lax, Secure di production); DB hanya menyimpan SHA-256 token.
- **Kontrol akses:** data milik orang lain → 404 (keberadaannya tidak dibocorkan), salah peran → 403.
  Detail tiket konselor tidak memuat identitas pelapor. Bukti dibuka lewat **signed URL** 5 menit + sesi konselor.
- **Log audit** untuk login, buka tiket/bukti, ubah tahap, jadwal, pengaturan, cabut sesi, dan aksi admin.
- **Email saksi** netral: tanpa nama pelapor, kode kasus, maupun isi kasus; tautan sekali pakai dan kedaluwarsa.

### Device key (kunci unik per perangkat)

Setiap browser/perangkat menerima cookie `satuara_device` (id acak 128-bit + tanda tangan HMAC, berlaku 1 tahun).

- **Rate limit dihitung per perangkat, bukan per IP.** Semua request FE lewat proxy Next.js (satu IP) dan
  mahasiswa di WiFi kampus berbagi IP; limiter per IP akan membuat semua orang berbagi jatah lalu error 429.
  Default `RATE_LIMIT_DEVICE_PER_MIN=600` (polling chat hanya ±12/menit per percakapan).
  Batas khusus: login 10/menit, tanda tangan saksi 10/15 menit, unggah bukti 30/menit.
- Penerbitan device key baru dibatasi per IP (`RATE_LIMIT_NEW_DEVICE_PER_MIN`) supaya menghapus cookie
  tidak bisa dipakai untuk lolos dari limit.
- **Sesi terikat perangkat:** satu sesi aktif per perangkat; cookie sesi yang disalin ke perangkat lain ditolak (401).
  `POST /auth/sessions/revoke-others` mengeluarkan semua perangkat lain.
- 429 selalu berformat `{"error":{"code":"rate_limited",…}}` + header `Retry-After`.

### API key

Semua `/api/<versi>/*` wajib header `X-API-Key` (kecuali `GET /` dan `GET /api/health`). Gagal → **403**
`invalid_api_key` (bukan 401, karena FE mengarahkan 401 ke halaman login).

- Format env: `API_KEYS=fe-web:<key>[,staging:<key>]`, key ≥ 32 karakter (`openssl rand -hex 32`).
- Dibandingkan dalam waktu konstan; nama klien (mis. `fe-web`) tercatat di log audit.
- **Rotasi tanpa downtime:** tambahkan key baru di `API_KEYS` → ganti `API_KEY` di FE → hapus key lama.
- `APIKEY_REQUIRED=false` hanya diizinkan saat `APP_ENV=development`.

## Versioning API

Versi ada di path: `/api/v1/…`, `/api/v2/…`. Versi aktif diatur `API_VERSIONS` (production `v1`).

Diatur di `internal/server/routes.go`:

- `registerV1` memanggil `RegisterRoutes` semua fitur (route stabil).
- v2 = `registerV2Overrides` **lalu** `registerV1`. Fiber memakai route yang didaftarkan pertama untuk
  method + path yang sama, jadi v2 mewarisi semua route v1 dan hanya revisi yang menggantikannya.

Mencoba revisi endpoint:
1. Tulis handler baru (mis. `internal/app/report/handler_v2.go`) dan daftarkan di `registerV2Overrides` dengan method + path yang sama.
2. Dev/staging: `API_VERSIONS=v1,v2`; FE mencoba dengan `NEXT_PUBLIC_API_PREFIX=/api/v2`.
3. Setelah stabil, pindahkan ke v1 atau jadikan v2 default, lalu isi `API_DEPRECATED_VERSIONS=v1` (+ `API_SUNSET`)
   supaya respons v1 membawa header `Deprecation`/`Sunset`.

Setiap respons membawa header `X-API-Version`. Versi yang tidak aktif → 404 `unsupported_api_version`.

## Endpoint (`/api/v1`)

Format sukses `{"data": …}` (tanpa isi → 204). Error `{"error":{"code","message","fields?"}}`; validasi → 422
`validation_failed` dengan **semua** field yang salah.

| Method | Path | Peran | Keterangan |
|---|---|---|---|
| GET | `/auth/oauth/login?next=` | – | Mulai login Google → 302 ke Google |
| GET | `/auth/oauth/callback` | – | Kembali dari Google → cookie sesi → 302 ke FE (gagal: `/login?error=`) |
| GET/POST | `/auth/demo?next=` | – | Halaman & proses akun demo (hanya bila `AUTH_DEMO_LOGIN` aktif) |
| GET | `/auth/me` | semua | `SessionUser` (+ data konselor) |
| POST | `/auth/logout` | – | 204 |
| POST | `/auth/sessions/revoke-others` | semua | 204 |
| GET | `/faculties` | semua | `Faculty[]` |
| GET | `/faculties/{id}/counselors` | semua | Konselor aktif + ULTKSP, `slotsLeftToday` |
| GET | `/counselors/{id}` | semua | `Counselor` |
| GET/PUT/DELETE | `/reports/draft` | mahasiswa | Draf (PUT parsial) |
| POST | `/reports/draft/evidence` | mahasiswa | Multipart `slot` 1–3, `file` JPG/PNG/PDF ≤ 10 MB (dicek dari isi file) |
| DELETE | `/reports/draft/evidence/{id}` | mahasiswa | 204 |
| POST | `/reports/draft/submit` | mahasiswa | `{honestyStatement}` → `{caseCode}`; wajib tepat 3 bukti & 3 saksi + `witnessConsent`; 409 bila konselor tidak tersedia |
| GET | `/cases`, `/cases/{code}` | mahasiswa | `CaseSummary` milik sendiri |
| GET | `/conversations` | mahasiswa, konselor | Percakapan |
| POST | `/conversations/listening` | mahasiswa | Chat "ingin didengar dulu" dengan ULTKSP |
| GET | `/conversations/{id}/messages?after=` | mahasiswa, konselor | Polling pesan |
| POST | `/conversations/{id}/messages` | mahasiswa, konselor | `{body}` (1–4000 karakter) |
| POST | `/conversations/{id}/read` | mahasiswa, konselor | 204 |
| GET/POST | `/witness/sign/{token}` | – (saksi) | Status tautan / tanda tangan (410 bila tidak aktif) |
| GET | `/counselor/tickets/summary`, `/counselor/tickets?stage=` | konselor | Dasbor |
| GET | `/counselor/tickets/{code}` | konselor | `TicketDetail` (tanpa identitas pelapor) |
| PATCH | `/counselor/tickets/{code}/stage` | konselor | `{stage}` |
| GET | `/counselor/schedule?weekStart=` | konselor | `ScheduleWeek` |
| PUT | `/counselor/schedule/slots/{YYYY-MM-DDTHH:MM}` | konselor | `SlotUpdate`; `terisi` mengirim info jadwal ke chat |
| GET/PUT | `/counselor/settings` | konselor | `CounselorSettings` |
| GET | `/counselor/audit-log` | konselor | 100 entri terbaru |
| GET | `/files/evidence/{id}?exp=&sig=` | konselor | Bukti terdekripsi (signed URL dari detail tiket) |
| GET/POST | `/admin/counselors` | admin | Daftar / tambah (201, status `diundang`, 409 `email_taken`) |
| PATCH | `/admin/counselors/{id}` | admin | `{status: aktif\|nonaktif}`; nonaktif mencabut semua sesi |

Kontrak lengkap: `Frontend-SATUARA/docs/API_CONTRACT.md` dan `src/lib/api/types.ts`.

## Integrasi FE (untuk tim FE)

1. **Mode proxy wajib** (API key tidak boleh sampai ke browser):
   `.env.local` → `NEXT_PUBLIC_USE_MOCK=false`, `NEXT_PUBLIC_API_BASE_URL=` (kosong),
   `API_PROXY_TARGET=http://localhost:4010`, `API_KEY=<key fe-web dari API_KEYS BE>` (tanpa `NEXT_PUBLIC_`).
2. `src/middleware.ts`: sisipkan API key ke setiap request `/api/*` sebelum diteruskan ke BE:
   ```ts
   if (pathname.startsWith("/api/")) {
     const headers = new Headers(req.headers);
     headers.set("X-API-Key", process.env.API_KEY ?? "");
     return NextResponse.next({ request: { headers } });
   }
   // dan tambahkan "/api/:path*" ke config.matcher
   ```
3. `src/lib/config.ts`: `apiPrefix: process.env.NEXT_PUBLIC_API_PREFIX ?? "/api/v1"` (untuk mencoba `/api/v2`).
4. Tangani `fields` dari 422 di halaman Bukti/Saksi/Tinjau (tepat 3 bukti, 3 saksi, consent wajib).
5. Konselor: percakapan `tanpa_laporan` (chat "didengar dulu") sudah dikembalikan `GET /conversations`.
6. Login Google sudah sesuai `authService.startOAuthLogin` & `/login?error=` FE. Tambahkan kode `oauth_failed`
   / `oauth_unavailable` ke `LOGIN_ERRORS` bila ingin pesan khusus (sekarang jatuh ke pesan umum).
7. Mode demo dengan backend sungguhan (`NEXT_PUBLIC_DEMO_MODE=true`, `NEXT_PUBLIC_USE_MOCK=false`): tampilkan
   tautan "Masuk dengan akun demo" ke `${apiPrefix}/auth/demo?next=<next>` (navigasi biasa, bukan fetch) di
   halaman login, menggantikan tombol simulasi yang sekarang hanya bekerja di mode mock.
8. Production: `FE_BASE_URL` BE = domain FE; bila FE & API beda server, tambahkan IP server FE ke `TRUSTED_PROXIES`.

## Test

```bash
go test ./...                                   # unit test (integration otomatis dilewati)

# integration test (aplikasi lengkap + Postgres; database ini DIKOSONGKAN setiap run)
docker compose -f compose.dev.yaml exec db createdb -U <DB_USER> satuara_test
TEST_DATABASE_URL="postgres://<DB_USER>:<DB_PASSWORD>@localhost:5410/satuara_test?sslmode=disable" go test ./tests/integration/...

# E2E dengan curl terhadap stack dev yang sedang berjalan (butuh Python untuk membaca JSON)
bash scripts/e2e.sh "$PWD/.env" /tmp/satuara-e2e
```

CI (`.github/workflows/deploy-main.yml`) menjalankan gofmt, vet, `go test -race` (unit + integration dengan
Postgres service), build, dan build image production; deploy ke VPS hanya saat push ke `main`.

## Production (VPS)

`compose.prod.yaml` membaca `.env` yang ditulis workflow dari secret `ENV_PROD`. Wajib terisi:
`PORT DB_PORT DB_USER DB_PASSWORD DB_NAME SESSION_SECRET ENCRYPTION_KEY EMAIL_HMAC_KEY API_KEYS FE_BASE_URL CLOUDINARY_URL GOOGLE_CLIENT_ID GOOGLE_CLIENT_SECRET`
(+ `OAUTH_REDIRECT_URL` https bila FE tidak di `FE_BASE_URL`). Halaman akun demo mati di production kecuali
`AUTH_DEMO_LOGIN=true` (butuh `SEED_DEMO=true`; jangan dinyalakan di server berisi laporan sungguhan karena
admin demo bisa mengelola akun konselor).
Simpan cadangan `ENCRYPTION_KEY` dengan aman: tanpa kunci ini data terenkripsi tidak bisa dibaca.
`SEED_DEMO=true` mengisi data demo di production (mis. untuk Final Day).
