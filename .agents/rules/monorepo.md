---
description: JOKER monorepo structure, ports, package manager, and workspace conventions
---

# Monorepo Guidelines

This repository is a monorepo containing two top-level codebases:

- `backend/` — Go 1.24 REST API (Fiber v2 + GORM + MySQL + JWT + S3 Blob Storage)
- `frontend/` — Next.js 16 App Router web app (React 19 + TypeScript + Tailwind CSS v4 + DaisyUI v5)

## Ports & Local Development

- **Backend**: runs on `http://localhost:3000` (`bun run dev:backend`)
- **Frontend**: runs on `http://localhost:4000` (`bun run dev:frontend`)
- Do not change the frontend port to `3000` without updating `backend/main.go` and `backend/config/cors.go`.

## Package Manager & Scripts

- Always use **Bun** (`bun`, `bun add`, `bun run`) for JavaScript/TypeScript tasks—never mix `npm` or `yarn` lockfiles.
- Use root workspace scripts from `package.json`:
  - `bun run dev:frontend` / `bun run build:frontend` / `bun run lint:frontend`
  - `bun run dev:backend` / `bun run build:backend`

## Environment & Security

- Never commit `.env`, `.env.local`, or hardcoded secrets/credentials.
- Keep `frontend/.env.example` updated whenever new `NEXT_PUBLIC_*` variables are introduced.
