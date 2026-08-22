# Storage Frontend — Configuration

## Gateway-first architecture

```txt
Storage Frontend
      ↓  NEXT_PUBLIC_API_BASE_URL + paths
Gateway (default :9000)
      ↓  /v1/storage/* → /api/v1/*
Storage Backend (default :5004)
```

Auth flows use the same Gateway:

```txt
Frontend → Gateway /v1/auth/* → Auth Backend
```

## Environment variables

| Variable | Default | Description |
|---|---|---|
| `NEXT_PUBLIC_API_BASE_URL` | `http://127.0.0.1:9000` | Gateway root URL |
| `NEXT_PUBLIC_STORAGE_API_PATH` | `/v1/storage` | Storage prefix on Gateway |
| `NEXT_PUBLIC_AUTH_API_PATH` | `/v1/auth` | Auth prefix on Gateway |
| `NEXT_PUBLIC_APPLICATION_CODE` | `storage-admin` | `X-Application-Code` value |
| `NEXT_PUBLIC_DEFAULT_LANGUAGE` | `fa` | `fa` or `en` |
| `NEXT_PUBLIC_APP_NAME` | `Minisource Storage` | Document title / branding |
| `NEXT_PUBLIC_APP_URL` | `http://localhost:3001` | Public app URL |
| `NEXT_PUBLIC_API_TIMEOUT` | `30000` | Axios timeout (ms) |
| `NEXT_PUBLIC_MAX_FILE_SIZE_BYTES` | `52428800` | Client-side max upload (50MB) |
| `NEXT_PUBLIC_DIRECT_STORAGE_URL` | _(unset)_ | **Dev only** — bypass Gateway for storage |

### Legacy aliases (still supported)

| Variable | Notes |
|---|---|
| `NEXT_PUBLIC_GATEWAY_URL` | If set without `API_BASE_URL`, trailing `/v1` is stripped to get gateway root |
| `NEXT_PUBLIC_APP_CODE` | Alias for `APPLICATION_CODE` |

## Effective URLs

```txt
Storage API base = {API_BASE_URL}{STORAGE_API_PATH}
                 = http://127.0.0.1:9000/v1/storage

Auth API base    = {API_BASE_URL}{AUTH_API_PATH}
                 = http://127.0.0.1:9000/v1/auth
```

Examples:

```txt
POST http://127.0.0.1:9000/v1/storage/files
GET  http://127.0.0.1:9000/v1/storage/files?page=1
GET  http://127.0.0.1:9000/v1/storage/files/{id}/download
POST http://127.0.0.1:9000/v1/auth/login
```

## Request headers (injected by API client)

```http
Authorization: Bearer <access_token>
X-Tenant-Id: <tenant_id>
X-Application-Code: storage-admin
X-Language: fa
Accept-Language: fa-IR,fa;q=0.9,en;q=0.8
X-Request-Id: <uuid>
X-Correlation-Id: <uuid>
Idempotency-Key: <uuid>   # POST/PUT/PATCH/DELETE
```

## Direct backend override (local dev only)

```env
NEXT_PUBLIC_DIRECT_STORAGE_URL=http://127.0.0.1:5004
```

When set:

- Axios base URL becomes the direct host
- Storage paths use `/api/v1/...` (backend native)
- Auth still expects Gateway unless you also point auth separately
- **Do not use in production**

## Validation / fallbacks

All config is centralised in `src/config/index.ts`:

- Missing env → safe localhost Gateway defaults
- No hardcoded Storage backend port (`5004`) in request paths when Gateway mode is on
- Application code defaults to `storage-admin`

## CORS / Gateway requirements

Gateway must allow frontend origin and headers:

- `Authorization`, `Content-Type`
- `X-Tenant-Id`, `X-Application-Code`
- `X-Language`, `Accept-Language`
- `X-Request-Id`, `X-Correlation-Id`
- `Idempotency-Key`

Body size on Gateway should allow multipart uploads (configured to 100MB in local gateway config).
