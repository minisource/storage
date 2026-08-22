# Minisource Storage Frontend

Tenant-aware file management panel for the MiniSource Storage service.  
Built with Next.js 15, TypeScript, Tailwind CSS, TanStack Query v5, Zustand v5, Axios, and shadcn/ui.

---

## Stack

| Layer | Technology |
|---|---|
| Framework | Next.js 15 (App Router) |
| Language | TypeScript 5.7 |
| Styling | Tailwind CSS 3 + shadcn/ui |
| State | Zustand v5 |
| Data-fetching | TanStack Query v5 |
| HTTP | Axios 1.x |
| Testing | Vitest 2 + @testing-library/react |

---

## Setup

```bash
npm install
cp .env.example .env.local
npm run dev
```

Default app URL: `http://localhost:3000` (or configured port).

---

## Environment Variables

See [docs/storage-front-config.md](docs/storage-front-config.md) and `.env.example`.

| Variable | Default | Description |
|---|---|---|
| `NEXT_PUBLIC_API_BASE_URL` | `http://127.0.0.1:9000` | Gateway root |
| `NEXT_PUBLIC_STORAGE_API_PATH` | `/v1/storage` | Storage prefix on Gateway |
| `NEXT_PUBLIC_AUTH_API_PATH` | `/v1/auth` | Auth prefix on Gateway |
| `NEXT_PUBLIC_APPLICATION_CODE` | `storage-admin` | `X-Application-Code` |
| `NEXT_PUBLIC_DEFAULT_LANGUAGE` | `fa` | UI language |

Effective Storage API:

```txt
{API_BASE_URL}{STORAGE_API_PATH}  →  http://127.0.0.1:9000/v1/storage
```

---

## Scripts

```bash
npm run dev          # Development server
npm run build        # Production build
npm run start        # Production server
npm run lint         # ESLint
npm run type-check   # TypeScript check
npm run test         # Vitest (watch)
npm run test:run     # Vitest (CI)
```

---

## Architecture

- **Gateway-first**: all API calls go through `NEXT_PUBLIC_API_BASE_URL` (direct Storage override is opt-in for local dev only).
- **Tenant isolation**: switching tenants removes all `['storage']` React Query cache entries.
- **Security sanitiser**: mapper strips `storage_key`, `storage_provider`, `internal_path`, `object_key`, `path` before UI use.
- **Idempotency**: mutating requests get `Idempotency-Key` automatically.
- **DTO normalisation**: backend `original_name` / `mime_type` / `size` → frontend `original_file_name` / `content_type` / `size_bytes`.

## Docs

- [Discovery](docs/storage-front-discovery.md)
- [Config](docs/storage-front-config.md)
- [Gateway/Backend changes](docs/storage-front-backend-gateway-changes.md)
- [Security checklist](docs/storage-front-security-checklist.md)
