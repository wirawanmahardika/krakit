.PHONY: help dev-frontend build-frontend lint-frontend dev-backend build-backend build-migrate build migrate-up migrate-down migrate-version migrate-create migrate-force

help:
	@echo "Krakit Monorepo Commands:"
	@echo "  make dev-frontend                 Run Next.js frontend dev server (port 4000)"
	@echo "  make build-frontend               Build Next.js frontend for production"
	@echo "  make lint-frontend                Run ESLint on frontend"
	@echo "  make dev-backend                  Run Go Fiber backend dev server (port 3000)"
	@echo "  make build-backend                Build Go backend binary to backend/bin/krakit-backend"
	@echo "  make build-migrate                Build Go migrator binary to backend/bin/krakit-migrate"
	@echo "  make migrate-up                   Apply all pending database migrations"
	@echo "  make migrate-down [steps=1|all]   Roll back database migrations (default: 1 step)"
	@echo "  make migrate-version              Show current database migration version"
	@echo "  make migrate-create name=<name>   Create new timestamped .up.sql and .down.sql files"
	@echo "  make migrate-force version=<ver>  Force set migration version (recover dirty state)"
	@echo "  make build                        Build both frontend and backend"

dev-frontend:
	cd frontend && bun run dev

build-frontend:
	cd frontend && bun run build

lint-frontend:
	cd frontend && bun run lint

dev-backend:
	cd backend && go run ./cmd/api

build-backend:
	cd backend && go build -o bin/krakit-backend ./cmd/api

build-migrate:
	cd backend && go build -o bin/krakit-migrate ./cmd/migrate

migrate-up:
	cd backend && go run ./cmd/migrate up

migrate-down:
	cd backend && go run ./cmd/migrate down $(steps)

migrate-version:
	cd backend && go run ./cmd/migrate version

migrate-create:
	@if [ -z "$(name)" ]; then echo "Usage: make migrate-create name=<migration_name>"; exit 1; fi
	cd backend && go run ./cmd/migrate create $(name)

migrate-force:
	@if [ -z "$(version)" ]; then echo "Usage: make migrate-force version=<version>"; exit 1; fi
	cd backend && go run ./cmd/migrate force $(version)

build: build-frontend build-backend build-migrate
