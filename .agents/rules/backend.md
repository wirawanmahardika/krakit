---
description: Backend coding standards for Go, Fiber v3, GORM, JWT auth, and modular architecture
---

# Backend Guidelines (`backend/`)

## Architecture & Layers

Follow the modular structure in `backend/`:

- `cmd/api/main.go` & `cmd/migrate/main.go` — Entrypoints for API server (`localhost:3000`) and DB migrations
- `internal/config/` — Environment configuration & CORS (`AllowOrigins` includes `http://localhost:4000`)
- `internal/server/server.go` — Module wiring, route groups, and centralized error handler
- `internal/server/middleware/auth.go` — `JwtAuth` for authenticated users and `AuthAdmin` for admin-only routes
- `internal/modules/<domain>/` — Self-contained domain modules (`auth`, `user`, `step`, `tutorial`, `tutorialtambahan`, `overview`) with `module.go`, `handler.go`, `service.go`, `repository.go`, and `entity.go`/`dto.go`
- `internal/platform/` — Infrastructure (`database`, `storage`, `token`)

## Route Protection

- Public routes (`POST /login`, `POST /auth/refresh`, `POST /auth/logout`) are registered on the root `app`.
- Authenticated routes (`/steps`, `/step/:id`, `/tutorials`, `/tutorial/:id`, `/tutorial/:id_tutorial/tutorial-tambahans`, `/learning/overview`) use the `authenticated` group (`middleware.JwtAuth`).
- Admin routes (`/admin/*`, including `/admin/dashboard`) use the `admin` group (`middleware.AuthAdmin`).

## Environment & Safety

- Load secrets from `backend/.env` (never hardcode credentials or JWT secrets).
- Verify Go changes with `cd backend && go test ./...` and `make build-backend`.
