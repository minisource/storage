# Storage Frontend — Final Integration Report

**Date:** 2026-07-14  
**Project:** `C:\ActiveProjects\MiniSource\storage\front`

---

## 1. Summary

The Storage frontend is a Next.js 15 App Router admin panel that talks to Storage (and Auth) **only through the Gateway** by default. Shared Axios client injects auth, tenant, application, language, tracing, and idempotency headers. File list, upload, details, download/preview, delete, signed URL, dashboard, and tenant switch are implemented. Internal storage fields are stripped before UI use. Lint, type-check, unit tests, and production build all pass.

---

## 2. Project discovery

| Item | Value |
|---|---|
| Path | `C:\ActiveProjects\MiniSource\storage\front` |
| Framework | Next.js 15 (App Router) + React 19 |
| Language | TypeScript 5.7 |
| Package manager | npm |
| Routing | App Router (`src/app`) |
| State | Zustand (auth/tenant/ui) + TanStack Query v5 |
| API client | Axios singleton + service modules |
| i18n | Custom `LanguageProvider` (fa/en) + header injection |

Full discovery: [storage-front-discovery.md](./storage-front-discovery.md)

---

## 3. Env / config

- `.env.example` documents Gateway-first vars
- `src/config/index.ts` centralises env with safe Gateway defaults
- Optional `NEXT_PUBLIC_DIRECT_STORAGE_URL` for local bypass only

See [storage-front-config.md](./storage-front-config.md)

---

## 4. Gateway integration

| Item | Value |
|---|---|
| Base URL | `NEXT_PUBLIC_API_BASE_URL` → default `http://127.0.0.1:9000` |
| Storage path | `/v1/storage` → upstream `/api/v1/*` |
| Auth path | `/v1/auth` |
| Public share | `/share/*` (public policy) |
| Headers | Auth, X-Tenant-Id, X-Application-Code, language, request/correlation IDs, Idempotency-Key |
| Upload | multipart FormData through Gateway (maxBodyBytes 100MB) |
| Download | `responseType: 'blob'` |

Gateway changes: [storage-front-backend-gateway-changes.md](./storage-front-backend-gateway-changes.md)

---

## 5. Auth integration

| Feature | Status |
|---|---|
| Login (password) | ✅ `/v1/auth/login` |
| OTP request/verify | ✅ `/otp/send`, `/otp/verify` |
| Token persistence | localStorage / sessionStorage (remember me) |
| Restore on refresh | ✅ `restoreAuth` in main layout |
| User profile | ✅ `/userinfo` → tenants |
| Logout | ✅ API + clear stores |
| Protected routes | ✅ main layout redirect |
| 401 refresh / login | ✅ single-flight refresh |

---

## 6. Tenant / application context

- Tenant selector in header
- Persist `activeTenantId` in Zustand
- `X-Tenant-Id` on requests
- `X-Application-Code` from env (default `storage-admin`), filterable on file list
- Tenant switch: `removeQueries(['storage'])`
- Query keys include filters (tenant + application_code)

---

## 7. API client

| File | Role |
|---|---|
| `src/lib/api-client.ts` | Axios + interceptors + unwrap + 401/403 |
| `src/lib/error-parser.ts` | Localised storage error mapping |
| `src/lib/file-mapper.ts` | DTO normalise + strip internals |
| `src/api/services/*` | Domain APIs |

Upload: FormData + progress + Idempotency-Key  
Download: Blob + Content-Disposition filename

---

## 8. Storage API methods

| Method | Implemented |
|---|---|
| `uploadFile` | ✅ |
| `getFile` / metadata | ✅ |
| `listFiles` | ✅ filters + page |
| `downloadFile` / `downloadFileWithMeta` | ✅ |
| `deleteFile` | ✅ |
| `updateFile` | ✅ |
| `restoreFile` | ✅ client (backend may 404) |
| `createSignedUrl` | ✅ GET `/files/:id/url` |

---

## 9–15. UI surfaces

| Surface | Route / component | Status |
|---|---|---|
| File list / explorer | `/files` | ✅ |
| Upload | `/files/upload` | ✅ |
| File details | `/files/[id]` | ✅ |
| Download / preview | hooks + FilePreview | ✅ |
| Delete | confirm dialog | ✅ |
| Restore | optional prop (hidden by default) | Client ready |
| Signed URL | ShareLinkForm on detail | ✅ |
| Dashboard | `/dashboard` usage | ✅ |

---

## 16. Error / i18n

- `parseStorageError` maps known codes to fa/en
- Headers: `X-Language`, `Accept-Language`
- UI language via LanguageProvider

---

## 17. Security checklist

See [storage-front-security-checklist.md](./storage-front-security-checklist.md) — all items **Pass** at frontend layer. Backend remains the enforcement boundary.

---

## 18. Backend / Gateway changes

- Gateway: storage routes, public share, CORS headers, 100MB body limit, correct `/api/v1` upstream prefix
- Storage backend: no required code changes for core CRUD

---

## 19. Tests

| Suite | Result |
|---|---|
| `npm run test:run` | **8/8 passed** |
| Coverage areas | config gateway defaults, file-mapper strip/normalise, envelope unwrap |

---

## 20. Commands run

| Command | Result |
|---|---|
| `npm run test:run` | Pass |
| `npm run type-check` | Pass |
| `npm run lint` | Pass (no warnings/errors) |
| `npm run build` | Pass (Next.js 15.5) |

---

## 21. Docs

- `docs/storage-front-discovery.md`
- `docs/storage-front-config.md`
- `docs/storage-front-backend-gateway-changes.md`
- `docs/storage-front-security-checklist.md`
- `docs/storage-front-final-report.md` (this file)
- `.env.example`, `README.md`

---

## 22. Notable source areas

```txt
src/config/index.ts
src/lib/api-client.ts
src/lib/file-mapper.ts
src/lib/error-parser.ts
src/api/services/files.ts
src/api/services/auth.ts
src/stores/auth.store.ts
src/stores/tenant.store.ts
src/app/(auth)/login/page.tsx
src/app/(main)/files/**
src/components/storage/**
```

---

## 23. Known limitations / TODOs

1. **Restore**: backend has no restore route; UI does not offer restore unless `onRestore` is wired.
2. **Permanent delete**: not implemented (backend not exposed as admin permanent purge).
3. **httpOnly cookies**: tokens still in web storage (browser SPA pattern); prefer cookie session if Auth supports it later.
4. **E2E against live Gateway**: unit tests only; manual E2E with Gateway+Storage+Auth recommended.
5. **Folder browser UI**: folders API client exists; full folder tree UI not built.
6. **Chunked uploads**: uploads service exists; multi-part session UI not primary path.

---

## 24. Explicit confirmation

| Requirement | Confirmed |
|---|---|
| Frontend uses Gateway by default | ✅ |
| No hardcoded Storage backend URL in request paths | ✅ (only Gateway default `127.0.0.1:9000`) |
| Authorization is sent | ✅ |
| X-Tenant-Id is sent | ✅ |
| X-Application-Code is sent | ✅ |
| Upload uses multipart/form-data | ✅ |
| Download handles binary/blob | ✅ |
| Service tokens/secrets not exposed | ✅ |
| object_key / internal_path not shown to users | ✅ stripped in mapper |
| Tenant switch prevents stale cross-tenant data | ✅ `removeQueries(['storage'])` |
