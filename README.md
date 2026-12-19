# Krakit Monorepo

Monorepo yang menyatukan seluruh codebase **Krakit** (*Rakit Project IT Sambil Belajar*) ke dalam dua direktori utama:

- `backend/` — REST API menggunakan Go (Fiber v2 + GORM + PostgreSQL + JWT)
- `frontend/` — Aplikasi web Next.js 16 (App Router + Tailwind CSS v4 + DaisyUI v5) yang menggabungkan:
  - **Landing Page**: `/`
  - **Learning App (User)**: `/login`, `/home`, `/learn`, `/watch/[id_step]/tutorial/[id_tutorial]`
  - **Admin Panel**: `/admin/login`, `/admin`, `/admin/user/*`, `/admin/step/*`, `/admin/tutorial/*`, `/admin/tutorial-tambahan/*`

## Menjalankan Project

### Frontend
1. Salin `frontend/.env.example` menjadi `frontend/.env.local` dan sesuaikan nilainya.
2. Jalankan development server:
   ```bash
   make dev-frontend
   ```

### Backend
```bash
make dev-backend
```

Lihat semua perintah yang tersedia dengan `make help`.
