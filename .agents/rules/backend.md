---
description: Backend coding standards for Go, Fiber v2, GORM, JWT auth, and CORS
---

# Backend Guidelines (`backend/`)

## Architecture & Layers

Follow the existing layered structure in `backend/`:

- `main.go` — Route registration, middleware wiring, and server startup (`localhost:3000`)
- `config/` — Fiber and CORS configuration (`AllowOrigins` includes `http://localhost:4000`)
- `middleware/` — `JwtAuth` for authenticated users and `AuthAdmin` for admin-only routes
- `controller/` — HTTP request parsing and Fiber response formatting
- `service/` — Business logic and GORM queries
- `model/` — Database models and DTOs
- `db/` — PostgreSQL connection (`connect.go`) and migrations (`db/migration/`)
- `storage/` — S3-compatible blob storage (`blob_storage.go`) for thumbnails and videos

## Route Protection

- Public routes (e.g., `POST /login`) must be registered **before** `app.Use(middleware.JwtAuth)`.
- User routes (`/steps`, `/step/:id`, `/tutorials`, `/tutorial/:id`, `/tutorial/:id_tutorial/tutorial-tambahans`) require `JwtAuth`.
- Admin routes (`/admin/*`) must be registered **after** `app.Use(middleware.AuthAdmin)`.

## Environment & Safety

- Load environment variables (`ADMIN`, `ADMIN_PASSWORD`, `AWS_BUCKET`, `AWS_ENDPOINT`, and DB config) from `backend/.env` rather than hardcoding secrets.
- Verify Go changes compile with `make build-backend` (or `cd backend && go build ./...`).
