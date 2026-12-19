---
description: Frontend coding standards for Next.js 16 App Router, Tailwind CSS v4, DaisyUI v5, and auth/API layers
---

# Frontend Guidelines (`frontend/`)

## Next.js 16 & Cache Components

- `next.config.ts` enables `cacheComponents: true` and `partialPrefetching: true`.
- Any Client Component using dynamic URL hooks (`useParams()`, `usePathname()`, `useSearchParams()`) **must** be rendered inside a `<Suspense>` boundary so `next build` succeeds without prerender errors.
- Keep `frontend/AGENTS.md` intact (managed by Next.js).

## App Router Structure

- `/` (`app/page.tsx`) — Public landing page (`components/landing/*`)
- `/login` (`app/login/page.tsx`) — User login
- `app/(learning)/` — Authenticated user learning area (`/home`, `/learn`, `/watch/[id_step]/tutorial/[id_tutorial]`)
- `/admin/login` (`app/admin/login/page.tsx`) — Admin login
- `app/admin/(panel)/` — Admin CRUD panel (`/admin`, `/admin/user/*`, `/admin/step/*`, `/admin/tutorial/*`, `/admin/tutorial-tambahan/*`)

## Shared Layers & Auth

- Use `AxiosAuth` (`lib/axios.ts`) for user endpoints and `AxiosAdminAuth` for `/admin/*` endpoints.
- Use `useUserAuth()` for user pages and `useAdminAuth()` for admin panel pages (`hooks/useAuth.ts`).
- Keep shared domain types in `types/` (`user.ts`, `step.ts`, `tutorial.ts`, `tutorialTambahan.ts`) and toast helpers in `lib/toast.ts`.
- Read public env vars via `process.env.NEXT_PUBLIC_*` (never `import.meta.env`).

## Styling (Tailwind CSS v4 + DaisyUI v5)

- Use Tailwind CSS v4 canonical utilities (e.g., `shrink-0`, `bg-linear-to-*`, spacing scale tokens instead of arbitrary pixel values).
- Use DaisyUI v5 component classes (`btn`, `card`, `modal`, `dock`, `table`, `steps`, `collapse`, `input`, `select`, `textarea`) with the `dark` theme configured in `app/globals.css`.

## Verification

- Before finishing frontend changes, run `bun run lint:frontend` and `bun run build:frontend`.
