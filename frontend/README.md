# Krakit Frontend

Aplikasi web untuk platform **Krakit** (*Rakit Project IT Sambil Belajar*), menggabungkan **Landing Page**, **Learning App**, dan **Admin Panel** dalam satu project Next.js App Router.

## Tech Stack

- **Framework**: Next.js 16 (App Router) & React 19
- **Bahasa**: TypeScript
- **Styling**: Tailwind CSS v4 & DaisyUI v5
- **Animasi & Ikon**: Framer Motion & Lucide React
- **HTTP Client**: Axios
- **Notifikasi**: React Toastify
- **Package Manager**: Bun (`bun@1.5.0`)

## Struktur Direktori

```text
frontend/
├── app/
│   ├── page.tsx                  # Landing page (/)
│   ├── login/                    # Login user (/login)
│   ├── (learning)/               # Learning app (user)
│   │   ├── home/                 # Beranda user (/home)
│   │   ├── learn/                # Daftar materi & step (/learn)
│   │   └── watch/                # Halaman nonton tutorial (/watch/[id_step]/tutorial/[id_tutorial])
│   └── admin/
│       ├── login/                # Login admin (/admin/login)
│       └── (panel)/              # Admin panel (/admin, /admin/user/*, /admin/step/*, /admin/tutorial/*, /admin/tutorial-tambahan/*)
├── components/
│   ├── landing/                  # Komponen halaman utama
│   ├── learning/                 # Komponen learning app
│   ├── admin/                    # Komponen panel admin (Sidebar, Modal)
│   ├── BrandLogo.tsx
│   └── ToastProvider.tsx
├── hooks/
│   ├── useAuth.ts                # Hook autentikasi
│   └── reducers/                 # Reducer state untuk user, step, tutorial, tutorial tambahan
├── lib/
│   ├── axios.ts                  # Instance Axios menuju backend API
│   ├── directToWa.ts             # Helper redirect ke WhatsApp
│   └── toast.ts                  # Helper notifikasi toast
├── types/                        # Definisi tipe TypeScript
└── public/                       # Aset statis (gambar, ikon, logo)
```

## Konfigurasi Environment

Salin `.env.example` menjadi `.env.local` lalu sesuaikan nilainya:

```bash
cp .env.example .env.local
```

| Variable | Contoh | Keterangan |
| --- | --- | --- |
| `NEXT_PUBLIC_SERVER_URL` | `http://localhost:3000` | Base URL REST API backend |
| `NEXT_PUBLIC_WA` | `6281234567890` | Nomor WhatsApp kontak (format internasional tanpa `+`) |

## Menjalankan Project

Install dependensi (jika belum):

```bash
bun install
```

Jalankan development server dari root monorepo:

```bash
make dev-frontend
```

Atau dari dalam folder `frontend/`:

```bash
bun run dev
```

Aplikasi berjalan secara default di `http://localhost:4000`.

## Script & Verifikasi

```bash
bun run dev     # Development server (port 4000)
bun run build   # Build production
bun run start   # Jalankan hasil build (port 4000)
bun run lint    # Cek lint dengan ESLint
```

Dari root monorepo, tersedia juga:

```bash
make build-frontend
make lint-frontend
```
