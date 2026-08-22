# Storage Frontend — Security / Privacy Checklist

| Check | Result |
|---|---|
| Gateway is default API entrypoint | **Pass** — `NEXT_PUBLIC_API_BASE_URL` + `/v1/storage` |
| No hardcoded Storage backend URL in source | **Pass** — only env defaults for Gateway root |
| Authorization sent on authenticated requests | **Pass** — interceptor |
| `X-Tenant-Id` sent | **Pass** |
| `X-Application-Code` sent | **Pass** |
| Language headers sent | **Pass** |
| Request / correlation IDs sent | **Pass** |
| Idempotency-Key on mutations | **Pass** |
| Multipart upload | **Pass** — FormData, Content-Type boundary left to runtime |
| Binary download as Blob | **Pass** |
| Service tokens not in frontend | **Pass** |
| `storage_key` / `internal_path` / `object_key` / `path` not shown | **Pass** — stripped in mapper |
| Tenant switch clears cache | **Pass** — `removeQueries(['storage'])` |
| Query keys include tenant / app code | **Pass** |
| Private file preview uses authenticated download | **Pass** — public `download_url` only used when `visibility === 'public'`; otherwise auth blob |
| Quarantined / deleted not downloadable/previewable in UI | **Pass** (backend must still enforce) |
| Public visibility warning in UI | **Pass** |
| 401 → refresh / login | **Pass** |
| Secrets not logged | **Pass** — no token logging |

**Reminder:** Frontend filters and UI guards are not security boundaries. Storage backend must enforce tenant isolation, scopes, and visibility.
