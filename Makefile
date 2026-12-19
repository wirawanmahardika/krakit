.PHONY: help dev-frontend build-frontend lint-frontend dev-backend build-backend build

help:
	@echo "Krakit Monorepo Commands:"
	@echo "  make dev-frontend     Run Next.js frontend dev server (port 4000)"
	@echo "  make build-frontend   Build Next.js frontend for production"
	@echo "  make lint-frontend    Run ESLint on frontend"
	@echo "  make dev-backend      Run Go Fiber backend dev server (port 3000)"
	@echo "  make build-backend    Build Go backend binary to backend/bin/krakit-backend"
	@echo "  make build            Build both frontend and backend"

dev-frontend:
	cd frontend && bun run dev

build-frontend:
	cd frontend && bun run build

lint-frontend:
	cd frontend && bun run lint

dev-backend:
	cd backend && go run .

build-backend:
	cd backend && go build -o bin/krakit-backend .

build: build-frontend build-backend
