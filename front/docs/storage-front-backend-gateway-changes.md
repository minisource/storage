# Backend / Gateway changes made for Storage Frontend integration

## Gateway (`C:\ActiveProjects\MiniSource\gateway\backend`)

### `config/config.yaml` (local active config)

1. **Added Storage route** (before YadYar catch-all):

```yaml
- id: "storage"
  pathPrefix: "/v1/storage"
  upstream: "storage"
  stripPrefix: "/v1/storage"
  upstreamPathPrefix: "/api/v1"
  policy: "authenticated"
  methods: ["GET", "POST", "PUT", "PATCH", "DELETE"]
```

Mapping example:

```txt
Client:  POST /v1/storage/files
Upstream: POST /api/v1/files  → storage:5004
```

2. **Added public share route:**

```yaml
- id: "storage-share-public"
  pathPrefix: "/share"
  upstream: "storage"
  upstreamPathPrefix: "/share"
  policy: "public"
  methods: ["GET"]
```

3. **Raised `maxBodyBytes`** from 10MB → 100MB for multipart uploads.

4. **Expanded CORS `allowedHeaders`** for tenant, app code, language, correlation, idempotency.

### `config/gateway_config.go` (defaults)

- Storage default `UpstreamPathPrefix` corrected from `/v1` → `/api/v1`
- Added `PATCH` method
- Added public `/share` route

## Storage backend

No code changes required for core list/upload/download/delete.

### Documented backend gaps (not changed)

| Item | Notes |
|---|---|
| Restore endpoint | Frontend has optional `restoreFile`; backend has no route — UI does not offer restore by default |
| Response may include `storage_provider` / `path` | Backend clears `storage_key` on Get/Update; frontend still strips remaining internal fields |
| Envelope uses `result` | Frontend unwraps `result` and `data` |
| Default application code | Backend defaults missing header to `storage`; frontend sends `storage-admin` |

## Security notes

- Private downloads still require auth through Gateway + Storage middleware
- Public files are explicit via `visibility` / share tokens
- Service client secrets remain backend-only
