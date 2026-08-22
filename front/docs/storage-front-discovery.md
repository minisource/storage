# Storage Frontend — Discovery Report

**Date:** 2026-07-13  
**Project path:** `C:\ActiveProjects\MiniSource\storage\front`

---

## 1. Project path

```txt
C:\ActiveProjects\MiniSource\storage\front
```

## 2. Framework

- **Next.js 15** (App Router)
- React 19

## 3. Language

- **TypeScript** 5.7

## 4. Package manager

- **npm** (`package-lock.json`, engines: node ≥ 20, npm ≥ 10)

## 5. Routing system

- Next.js App Router under `src/app/`
- Route groups:
  - `(auth)/login` — public login
  - `(main)/files`, `(main)/files/upload`, `(main)/files/[id]`, `(main)/dashboard` — protected

## 6. State management

- **Zustand v5** — auth, tenant, UI stores (`src/stores/`)
- **TanStack Query v5** — server state for files/usage

## 7. API client

- **Axios 1.x** singleton (`src/lib/api-client.ts`)
- Service modules under `src/api/services/`
- Response normalisation via `src/lib/file-mapper.ts`

## 8. Auth / token storage

- Access + refresh tokens in `localStorage` or `sessionStorage` (remember-me)
- Zustand `auth-storage` persist
- Login: password + OTP (via Gateway Auth)
- 401 → single-flight refresh → redirect `/login`
- No service tokens in frontend

## 9. Tenant handling

- `useTenantStore` persists `activeTenantId` / name / list
- `TenantSelector` in header
- `X-Tenant-Id` injected on every request
- Tenant switch calls `removeQueries(['storage'])` to prevent stale cross-tenant data

## 10. i18n / language

- `src/shared/i18n/` — `LanguageProvider`, `fa`/`en`
- Headers: `X-Language`, `Accept-Language`
- Default language from `NEXT_PUBLIC_DEFAULT_LANGUAGE` (default `fa`)

## 11. Existing pages / screens

| Route | Purpose |
|---|---|
| `/login` | Password + OTP login |
| `/files` | File list / explorer |
| `/files/upload` | Upload form |
| `/files/[id]` | File details + share URL |
| `/dashboard` | Storage usage overview |
| `/` | Root redirect |

## 12. Existing components

- Layout: header, sidebar, tenant-selector
- Storage: file-list-table, file-filters, file-upload-form, file-details, file-preview, delete-confirm-dialog, share-link-form, status badge, public visibility warning
- UI: shadcn/radix primitives

## 13. Env / config

See `.env.example` and `docs/storage-front-config.md`.

Primary vars:

- `NEXT_PUBLIC_API_BASE_URL`
- `NEXT_PUBLIC_STORAGE_API_PATH`
- `NEXT_PUBLIC_AUTH_API_PATH`
- `NEXT_PUBLIC_APPLICATION_CODE`

## 14. Scripts

| Command | Purpose |
|---|---|
| `npm run dev` | Dev server |
| `npm run build` | Production build |
| `npm run lint` | ESLint |
| `npm run type-check` | `tsc --noEmit` |
| `npm run test` / `test:run` | Vitest |

## 15. Backend API assumptions

Storage backend (`C:\ActiveProjects\MiniSource\storage\backend`):

| Operation | Method / path |
|---|---|
| Upload | `POST /api/v1/files` (multipart) |
| List | `GET /api/v1/files` |
| Metadata | `GET /api/v1/files/:id` |
| Download | `GET /api/v1/files/:id/download` |
| Thumbnail | `GET /api/v1/files/:id/thumbnail` |
| Signed URL | `GET /api/v1/files/:id/url?expires=` |
| Update | `PATCH /api/v1/files/:id` |
| Delete | `DELETE /api/v1/files/:id` |
| Shares | `POST/GET/DELETE /api/v1/shares`, `GET /api/v1/files/:file_id/shares` |
| Folders | `/api/v1/folders` |
| Uploads (chunked) | `/api/v1/uploads` |
| Settings / usage | `/api/v1/settings`, `/api/v1/settings/usage` |

**Required headers (backend middleware):**

- `Authorization: Bearer …`
- `X-Tenant-ID` (also accept `X-Tenant-Id`)
- `X-Application-Code` (default backend: `storage`)

**Error / success shape (go-common):**

```json
{ "success": true, "result": { ... }, "resultCode": 0, "message": "..." }
```

Errors may use `error` string or nested object. Frontend unwraps both `result` and `data`.

**DTO field names (backend → frontend mapper):**

| Backend | Frontend |
|---|---|
| `original_name` / `name` | `original_file_name` |
| `mime_type` | `content_type` |
| `size` | `size_bytes` |
| `url` | `download_url` |
| `hash` | `checksum` |

**Not implemented on backend:**

- `POST /files/:id/restore` — frontend method exists but UI does not offer restore by default

**Sensitive fields stripped client-side:**

- `storage_key`, `storage_provider`, `internal_path`, `object_key`, `path`

## 16. Gateway usage

Gateway path: `C:\ActiveProjects\MiniSource\gateway\backend`

Configured route (after this work):

```txt
GET/POST/...  /v1/storage/*  → storage upstream /api/v1/*
GET           /share/*       → storage /share/* (public)
```

Frontend default:

```txt
{API_BASE_URL}/v1/storage/files
→ http://127.0.0.1:9000/v1/storage/files
```

Auth:

```txt
{API_BASE_URL}/v1/auth/login
→ http://127.0.0.1:9000/v1/auth/login
```

## 17. Gaps / risks found during discovery

| Gap | Status after this work |
|---|---|
| Gateway `config.yaml` missing storage routes | **Fixed** — routes added |
| Gateway default upstream path was `/v1` not `/api/v1` | **Fixed** |
| Gateway body limit 10MB too small for uploads | **Raised** to 100MB |
| CORS missing tenant/app/idempotency headers | **Expanded** allowed headers |
| Frontend DTO mismatch vs backend | **Mapper** added |
| Envelope `result` vs `data` | **unwrapEnvelope** supports both |
| File detail / dashboard stubs | **Implemented** |
| List delete not wired | **Wired** |
| OTP path `/otp/request` vs `/otp/send` | **Fixed** |
| QueryClient not registered for tenant switch | **Fixed** in Providers |
| Restore endpoint missing on backend | Documented; UI optional |
| Backend may still return `storage_provider` / `path` | Stripped in mapper |

---

## Related projects

```txt
Storage backend: C:\ActiveProjects\MiniSource\storage\backend
Gateway:         C:\ActiveProjects\MiniSource\gateway
Auth backend:    C:\ActiveProjects\MiniSource\auth\backend
go-sdk:          C:\ActiveProjects\MiniSource\go-sdk
```
