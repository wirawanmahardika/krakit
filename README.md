# JOKER Monorepo

Monorepo yang menyatukan seluruh codebase JOKER ke dalam dua direktori utama:

- `backend/` — REST API menggunakan Go (Fiber v2 + GORM + MySQL + JWT)
- `frontend/` — Aplikasi web Next.js 16 (App Router + Tailwind CSS v4 + DaisyUI v5) yang menggabungkan:
  - **Landing Page**: `/`
  - **Learning App (User)**: `/login`, `/home`, `/learn`, `/watch/[id_step]/tutorial/[id_tutorial]`
  - **Admin Panel**: `/admin/login`, `/admin`, `/admin/user/*`, `/admin/step/*`, `/admin/tutorial/*`, `/admin/tutorial-tambahan/*`

## Menjalankan Project

### Frontend
1. Salin `frontend/.env.example` menjadi `frontend/.env.local` dan sesuaikan nilainya.
2. Jalankan development server:
   ```bash
   bun run dev:frontend
   ```

### Backend
```bash
bun run dev:backend
```
