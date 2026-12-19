# Krakit Backend

REST API untuk platform **Krakit** (*Rakit Project IT Sambil Belajar*), dibangun dengan arsitektur **Modular Monolith + Feature-Based** menggunakan Go dan Fiber v3.

## Tech Stack

- **Go**: `1.27.4`
- **HTTP Framework**: [Fiber v3](https://gofiber.io/) (`github.com/gofiber/fiber/v3`)
- **Auth**: JWT (`github.com/gofiber/contrib/v3/jwt`, `github.com/golang-jwt/jwt/v5`)
- **Database**: PostgreSQL dengan GORM & `pgx/v5`
- **Migration**: `golang-migrate/migrate/v4` dengan SQL ter-embed (`go:embed`)
- **Storage**: S3-compatible Object Storage (`aws-sdk-go-v2/service/s3`)

## Struktur Direktori

```text
backend/
├── cmd/
│   ├── api/                 # Entrypoint server REST API
│   └── migrate/             # CLI migrasi database (embedded SQL)
├── internal/
│   ├── config/              # Konfigurasi aplikasi (.env -> AppConfig), bebas dari Fiber
│   ├── server/              # HTTP transport layer (Fiber config, CORS, error handler, wiring)
│   │   ├── middleware/      # JWT auth, role guard admin, & extractor claims
│   │   └── request/         # Helper parsing params & file upload
│   ├── modules/             # Feature-based domain modules
│   │   ├── auth/            # Login & penerbitan JWT
│   │   ├── user/            # CRUD user (admin)
│   │   ├── step/            # CRUD & query step belajar
│   │   ├── tutorial/        # CRUD tutorial & upload media ke blob storage
│   │   └── tutorialtambahan/# CRUD sumber tutorial tambahan
│   └── platform/            # Infrastruktur murni (tanpa dependency ke Fiber)
│       ├── database/        # Koneksi PostgreSQL, error helper, & migrations/ (SQL + embed.go)
│       ├── storage/         # Abstraksi S3 blob storage
│       └── token/           # JWT token signing
├── .air.toml                # Konfigurasi live-reload (Air)
├── .env.example             # Template environment variable
└── go.mod
```

Setiap modul di `internal/modules/<fitur>/` mengikuti pola seragam: `entity.go`/`dto.go`, `repository.go`, `service.go`, `handler.go`, dan `module.go`.

## Konfigurasi Environment

Salin `.env.example` menjadi `.env` lalu sesuaikan nilainya:

```bash
cp .env.example .env
```

| Variable | Wajib | Default | Keterangan |
| --- | --- | --- | --- |
| `DB_URL` | Ya | `postgres://postgres:postgres@localhost:5432/krakit?sslmode=disable` | DSN PostgreSQL |
| `ADMIN` | Ya | - | Username akun admin |
| `ADMIN_PASSWORD` | Ya | - | Password akun admin |
| `JWT_SECRET` | Ya | - | Secret key HS256 minimal 32 byte (`openssl rand -base64 32`) |
| `JWT_ISSUER` | Tidak | `krakit-api` | Nilai claim `iss` pada JWT |
| `JWT_AUDIENCE` | Tidak | `krakit-client` | Nilai claim `aud` pada JWT |
| `JWT_ACCESS_TTL` | Tidak | `15m` | Masa berlaku Access Token (format Go duration) |
| `JWT_REFRESH_TTL` | Tidak | `168h` | Masa berlaku Refresh Token (default 7 hari) |
| `COOKIE_SECURE` | Tidak | `false` | Set `true` di production (HTTPS) untuk cookie refresh token |
| `COOKIE_SAME_SITE` | Tidak | `Lax` | Kebijakan SameSite cookie (`Lax`, `Strict`, atau `None`) |
| `SERVER_ADDR` | Tidak | `localhost:3000` | Alamat & port server HTTP |
| `CORS_ORIGINS` | Tidak | `http://localhost:4000,http://localhost:4001` | Daftar origin CORS (dipisah koma) |
| `AWS_BUCKET` | Untuk media | - | Nama bucket S3 |
| `AWS_REGION` | Tidak | `us-east-1` | Region S3 (gunakan `auto` untuk Cloudflare R2) |
| `AWS_ACCESS_KEY_ID` | Untuk media* | - | Access key ID (*opsional jika memakai IAM Role / default AWS credential chain) |
| `AWS_SECRET_ACCESS_KEY` | Untuk media* | - | Secret access key (*wajib jika `AWS_ACCESS_KEY_ID` diisi) |
| `AWS_SESSION_TOKEN` | Tidak | - | Session token sementara (STS), opsional |
| `AWS_ENDPOINT` | Tidak | - | Endpoint custom S3-compatible storage (misal `http://localhost:9000` untuk MinIO atau endpoint R2) |
| `AWS_PUBLIC_ENDPOINT` | Tidak | `AWS_ENDPOINT` | Endpoint publik khusus untuk presigned URL (berguna saat backend memakai endpoint internal Docker/VPC) |
| `AWS_USE_PATH_STYLE` | Tidak | `false` | Set `true` untuk MinIO/LocalStack/provider yang butuh path-style URL (`endpoint/bucket/key`) |

## Menjalankan Server

Dari root monorepo:

```bash
make dev-backend
```

Atau dari dalam folder `backend/`:

```bash
go run ./cmd/api
```

Server berjalan secara default di `http://localhost:3000`. Jika menggunakan [Air](https://github.com/air-verse/air) untuk live-reload, cukup jalankan `air` di dalam folder `backend/`.

## Database Migration

File SQL di `internal/platform/database/migrations/` di-embed langsung ke binary `cmd/migrate` menggunakan `//go:embed *.sql`, sehingga tidak memerlukan instalasi CLI `migrate` terpisah.

Jalankan perintah dari root monorepo:

```bash
make migrate-up                           # Jalankan semua migration pending
make migrate-down                         # Rollback 1 step (default)
make migrate-down steps=2                 # Rollback 2 step
make migrate-down steps=all               # Rollback semua migration
make migrate-version                      # Cek versi & status dirty
make migrate-create name=add_something    # Buat file .up.sql & .down.sql baru
make migrate-force version=20250427033515 # Reset versi jika status dirty
```

Atau jalankan langsung dari `backend/`:

```bash
go run ./cmd/migrate <command> [args]
```

## Build & Verifikasi

```bash
# Build binary API & migrator (dari root monorepo)
make build-backend
make build-migrate

# Vet & test (dari dalam folder backend/)
go build ./...
go vet ./...
go test -v ./...
```

## Ringkasan Endpoint

### Public
- `POST /login` — Login admin atau client; mengembalikan short-lived Access Token (`Bearer`) dan menyetel Refresh Token di cookie `HttpOnly` (`krakit_refresh_token`)
- `POST /auth/refresh` — Memutar (rotate) Refresh Token dari cookie `HttpOnly` dan menerbitkan Access Token baru (mendukung reuse detection)
- `POST /auth/logout` — Mencabut (revoke) Refresh Token di database dan menghapus cookie `HttpOnly`

### Authenticated (Bearer JWT)
- `GET /steps` — Daftar step milik user
- `GET /step/:id` — Detail step
- `GET /tutorials` — Daftar tutorial (opsional query `?id_step=<id>`)
- `GET /tutorial/:id` — Detail tutorial (termasuk presigned URL thumbnail & video untuk client)
- `GET /tutorial/:id_tutorial/tutorial-tambahans` — Daftar sumber tambahan untuk sebuah tutorial

### Admin (Bearer JWT + role `admin`)
- **Users**: `POST /admin/user`, `GET /admin/users`, `GET /admin/user/:id`, `PATCH /admin/user/update/:id`, `DELETE /admin/user/:id`
- **Steps**: `POST /admin/step`, `GET /admin/steps` (opsional `?join=true|false`), `PATCH /admin/step/update/:id`, `DELETE /admin/step/:id_step`
- **Tutorials**: `POST /admin/tutorial`, `GET /admin/tutorials`, `PATCH /admin/tutorial/update/:id`, `DELETE /admin/tutorial/:id_tutorial`
- **Tutorial Tambahan**: `POST /admin/tutorial-tambahan`, `GET /admin/tutorial-tambahans`, `GET /admin/tutorial-tambahan/:id`, `PATCH /admin/tutorial-tambahan/update/:id`, `DELETE /admin/tutorial-tambahan/:id`
