---
description: Frontend coding standards for Next.js 16 App Router, React 19, Tailwind CSS v4, DaisyUI v5, and native fetch API layer
---

# Frontend Guidelines (`frontend/`)

## Next.js 16, React 19 & Cache Components

- `next.config.ts` enables `cacheComponents: true` and `partialPrefetching: true`.
- Keep route `page.tsx` files and static sections as **Server Components** by default; push `"use client"` down to the smallest interactive leaf components.
- Any Client Component using dynamic URL hooks (`useParams()`, `usePathname()`, `useSearchParams()`) **must** be rendered inside a `<Suspense>` boundary so `next build` succeeds without prerender errors.
- Avoid calling `new Date()` directly in static Server Components when `cacheComponents: true` is enabled.
- Follow React 19 `react-hooks/set-state-in-effect`: never call `setState` synchronously inside `useEffect`; use `useSyncExternalStore` for browser/storage subscriptions and derived loading state (e.g. `loadedKey !== currentKey`) for param-driven fetches.
- Keep `frontend/AGENTS.md` intact (managed by Next.js).

## Native Tech Stack First (Zero Unnecessary Libraries)

- **Never use `axios`**. Always use the native `fetch` client in `lib/api.ts` (`authApi`, `learningApi`, `adminApi`, `apiFetch`, `logoutSession`) with `AbortController` cleanup.
- Prefer built-in platform and stack features before adding external libraries:
  - Notifications: native DaisyUI `toast` + `alert` (`lib/toast.ts`, `components/ToastProvider.tsx`) instead of `react-toastify`.
  - Date/number formatting: native `Intl.DateTimeFormat` (`lib/format.ts`) instead of `dayjs`.
  - Modals & animations: native `<dialog>` and CSS transitions instead of heavy animation libraries.

## App Router Structure

- `/` (`app/page.tsx`) — Public landing page (`components/landing/*`)
- `/login` (`app/login/page.tsx`) & `/admin/login` (`app/admin/login/page.tsx`) — Shared auth shell (`components/auth/LoginForm.tsx`)
- `app/(learning)/` — Authenticated student workspace (`/home`, `/learn`, `/watch/[id_step]/tutorial/[id_tutorial]`)
- `app/admin/(panel)/` — Admin Command Center (`/admin`, `/admin/user/*`, `/admin/step/*`, `/admin/tutorial/*`, `/admin/tutorial-tambahan/*`)

## Shared Layers & Auth

- Use `learningApi` for student endpoints (prefer `/learning/overview` to avoid N+1 waterfalls) and `adminApi` for `/admin/*` endpoints (`lib/api.ts`).
- Use `useUserAuth()` for student pages and `useAdminAuth()` for admin panel pages (`hooks/useAuth.ts`).
- Keep shared domain types in `types/` (`user.ts`, `step.ts`, `tutorial.ts`, `tutorialTambahan.ts`, `overview.ts`).
- Read public env vars via `process.env.NEXT_PUBLIC_*` (never `import.meta.env`).

## Styling (Tailwind CSS v4 + DaisyUI v5)

- Use Tailwind CSS v4 canonical utilities (`shrink-0`, `bg-linear-to-*`, `wrap-break-word`, spacing scale tokens instead of arbitrary pixel values).
- Use DaisyUI v5 semantic color tokens (`base-*`, `primary`, `secondary`, `accent`, `success`, `warning`, `error`) without `dark:` prefixes so both custom themes (`krakit-dark` and `krakit-light` in `app/globals.css`) work seamlessly.

## Verification

- Before finishing frontend changes, run `cd frontend && bun run lint` and `cd frontend && bun run build` (or `make lint-frontend` and `make build-frontend`).
