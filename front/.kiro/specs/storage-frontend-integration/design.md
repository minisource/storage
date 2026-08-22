# Design Document: Storage Frontend Integration

## Overview

The MiniSource Storage Frontend is a brand-new Next.js 15 App Router application that provides a tenant-aware file management panel. It connects to the Storage backend exclusively through the API Gateway, supporting the full file lifecycle: upload, list, view, download, preview, delete, restore, and share.

The project is bootstrapped from an empty directory and follows the conventions established in the MiniSource Auth Frontend — the reference implementation for stack, tooling, folder structure, and patterns.

### Key Design Goals

- **Gateway-first**: every API call routes through `NEXT_PUBLIC_GATEWAY_URL`; the Storage Backend is never called directly
- **Tenant isolation**: switching tenants invalidates all tenant-scoped cache and re-fetches data
- **Security by default**: `storage_key` and `internal_path` are filtered out at the API layer and never rendered
- **Parity with auth-front**: same stack, same conventions, easy for developers familiar with the auth panel to contribute

---

## Architecture

```mermaid
flowchart TD
    Browser["Browser\n(Next.js 15 App Router)"]
    subgraph Frontend
        Config["src/config/index.ts\n(env + defaults)"]
        ApiClient["src/lib/api-client.ts\n(Axios + interceptors)"]
        Stores["Zustand Stores\n(auth, tenant, ui)"]
        QueryHooks["TanStack Query hooks\n(useFiles, useTenant …)"]
        Pages["App Router Pages\n(/login /files /files/[id])"]
    end
    Gateway["API Gateway\nhttp://127.0.0.1:9000"]
    AuthSvc["Auth Service\nhttp://127.0.0.1:9001"]
    StorageSvc["Storage Backend\nhttp://127.0.0.1:5004"]

    Browser --> Pages
    Pages --> QueryHooks
    QueryHooks --> ApiClient
    ApiClient --> Config
    ApiClient --> Stores
    ApiClient --> Gateway
    Gateway --> StorageSvc
    Gateway --> AuthSvc
```

### Request lifecycle

1. Component calls a TanStack Query hook (e.g. `useFiles`)
2. Hook calls a typed API service function (`filesApi.list(...)`)
3. Service function invokes `api.get(...)` from `src/lib/api-client.ts`
4. Axios request interceptor reads auth store + tenant store + language and injects all required headers
5. Request goes to the Gateway; the Gateway proxies it to the Storage Backend
6. Response interceptor unwraps the API envelope `{ success, data }` or handles 401 refresh

---

## Components and Interfaces

### Directory Structure

```
src/
├── __tests__/
│   ├── setup.ts
│   └── storage/
│       ├── api-client-headers.test.ts
│       ├── upload-request.test.ts
│       ├── download-request.test.ts
│       ├── error-parser.test.ts
│       ├── file-list-query.test.ts
│       ├── tenant-switch-cache.test.ts
│       ├── file-details-security.test.tsx
│       └── delete-confirmation.test.tsx
├── api/
│   ├── base.ts                      (copied from auth-front)
│   ├── index.ts
│   └── services/
│       ├── files.ts
│       ├── folders.ts
│       ├── shares.ts
│       └── uploads.ts
├── app/
│   ├── (auth)/
│   │   └── login/page.tsx
│   ├── (main)/
│   │   ├── layout.tsx               (auth guard)
│   │   ├── dashboard/page.tsx
│   │   └── files/
│   │       ├── page.tsx             (list + filters + pagination)
│   │       ├── upload/page.tsx
│   │       └── [id]/page.tsx        (details + preview + actions)
│   ├── layout.tsx
│   └── page.tsx                     (redirect → /files)
├── components/
│   ├── layout/
│   │   ├── header.tsx
│   │   ├── sidebar.tsx
│   │   └── tenant-selector.tsx
│   ├── providers/
│   │   └── index.tsx
│   ├── storage/
│   │   ├── file-list-table.tsx
│   │   ├── file-filters.tsx
│   │   ├── file-details.tsx
│   │   ├── file-upload-form.tsx
│   │   ├── file-preview.tsx
│   │   ├── file-status-badge.tsx
│   │   ├── delete-confirm-dialog.tsx
│   │   ├── share-link-form.tsx
│   │   └── public-visibility-warning.tsx
│   └── ui/                          (shadcn/ui components)
├── config/
│   ├── index.ts                     (central config, env vars)
│   └── constants.ts                 (QUERY_KEYS, CACHE_TIME)
├── hooks/
│   ├── use-auth.ts
│   ├── use-tenant.ts
│   ├── use-files.ts
│   ├── use-file-upload.ts
│   └── use-file-download.ts
├── lib/
│   ├── api-client.ts                (Axios singleton + interceptors)
│   ├── error-parser.ts              (storage error code → message)
│   └── utils.ts
├── shared/
│   └── i18n/
│       ├── language.ts
│       ├── LanguageProvider.tsx
│       └── translations.ts          (storage error messages + UI strings)
├── stores/
│   ├── auth.store.ts                (same pattern as auth-front)
│   ├── tenant.store.ts              (NEW — active tenant + invalidation)
│   └── ui.store.ts
└── types/
    ├── storage.ts                   (StorageFile, FileFilter, etc.)
    ├── common.ts
    └── index.ts
```

### `src/lib/api-client.ts`

Extends the auth-front pattern with additional interceptor concerns:

- reads `activeTenantId` from `useTenantStore.getState()`
- generates UUID v4 per request for `X-Request-Id` and `X-Correlation-Id`
- injects `Idempotency-Key` (UUID v4) on POST / PUT / PATCH / DELETE methods
- supports `multipart/form-data` uploads (caller sets `Content-Type` explicitly via FormData; Axios detects boundary)
- supports `responseType: 'blob'` for downloads (caller passes it in request config)
- sanitises `StorageFile` responses: strips `storage_key` and `storage_provider` before returning

### `src/stores/tenant.store.ts`

```ts
interface TenantState {
  activeTenantId: string | null;
  activeTenantName: string | null;
  tenants: TenantSummary[];
  setActiveTenant: (id: string, name: string) => void;
  clearTenant: () => void;
}
```

Persisted in `localStorage` under key `tenant-storage`.  
`setActiveTenant` calls `queryClient.invalidateQueries({ queryKey: QUERY_KEYS.storage.all })` to flush all tenant-scoped data.

### `src/config/constants.ts` — Query Keys

```ts
export const QUERY_KEYS = {
  storage: {
    all: ['storage'] as const,
    files: {
      all: ['storage', 'files'] as const,
      list: (params?: FileFilter) => ['storage', 'files', 'list', params] as const,
      detail: (id: string) => ['storage', 'files', id] as const,
      shares: (id: string) => ['storage', 'files', id, 'shares'] as const,
    },
    folders: {
      all: ['storage', 'folders'] as const,
      list: (params?: Record<string, unknown>) => ['storage', 'folders', 'list', params] as const,
    },
  },
} as const;
```

---

## Data Models

### Core TypeScript Types (`src/types/storage.ts`)

```ts
// ── Enumerations ──────────────────────────────────────────────────────────────

export type FileVisibility = 'private' | 'tenant' | 'public';

export type FileStatus =
  | 'uploading'
  | 'uploaded'
  | 'processing'
  | 'available'
  | 'failed'
  | 'deleted'
  | 'quarantined';

// ── Primary resource ──────────────────────────────────────────────────────────

/**
 * StorageFile as returned by the API.
 * storage_key and storage_provider are NEVER included — they are stripped
 * by the API client sanitiser before the object reaches any component.
 */
export interface StorageFile {
  id: string;
  tenant_id: string;
  application_code: string;
  original_file_name: string;
  content_type: string;
  size_bytes: number;
  visibility: FileVisibility;
  status: FileStatus;
  category?: string;
  entity_type?: string;
  entity_id?: string;
  metadata?: Record<string, string>;
  created_at: string;
  updated_at?: string;
  deleted_at?: string;
  download_url?: string;
}

// ── Query / filter ────────────────────────────────────────────────────────────

export interface FileFilter {
  tenant_id?: string;
  application_code?: string;
  category?: string;
  entity_type?: string;
  entity_id?: string;
  visibility?: FileVisibility;
  status?: FileStatus;
  mime_type?: string;
  from_date?: string;
  to_date?: string;
  page?: number;
  page_size?: number;
  sort_by?: string;
  sort_order?: 'asc' | 'desc';
  search?: string;
}

// ── API response shapes ───────────────────────────────────────────────────────

export interface FileResponse {
  data: StorageFile;
  message?: string;
  success: boolean;
}

export interface FileListResponse {
  data: StorageFile[];
  meta: {
    page: number;
    page_size: number;
    total: number;
    total_pages: number;
  };
  success: boolean;
}

export interface FolderResponse {
  id: string;
  tenant_id: string;
  application_code: string;
  name: string;
  parent_id?: string;
  created_at: string;
  updated_at?: string;
}

export interface ShareResponse {
  id: string;
  file_id: string;
  token: string;
  url: string;
  expires_at?: string;
  max_downloads?: number;
  download_count: number;
  allow_preview: boolean;
  password_protected: boolean;
  created_at: string;
}

export interface UploadSessionResponse {
  session_id: string;
  upload_url: string;
  expires_at: string;
}

export interface StorageUsageResponse {
  tenant_id: string;
  total_bytes: number;
  file_count: number;
  by_status: Record<FileStatus, number>;
  by_visibility: Record<FileVisibility, number>;
}

// ── Upload / request DTOs ─────────────────────────────────────────────────────

export interface UploadFileRequest {
  file: File;
  category?: string;
  entity_type?: string;
  entity_id?: string;
  visibility?: FileVisibility;
  metadata?: Record<string, string>;
}

export interface CreateShareRequest {
  file_id: string;
  expires_in_hours?: number;
  max_downloads?: number;
  password?: string;
  allow_preview?: boolean;
}
```

### Tenant Summary Type (`src/types/common.ts` addition)

```ts
export interface TenantSummary {
  id: string;
  name: string;
  slug?: string;
}
```

### Storage Error Codes (`src/lib/error-parser.ts`)

```ts
export type StorageErrorCode =
  | 'storage_file_not_found'
  | 'storage_file_deleted'
  | 'storage_access_denied'
  | 'storage_tenant_required'
  | 'storage_application_required'
  | 'storage_invalid_file_type'
  | 'storage_invalid_file_extension'
  | 'storage_file_too_large'
  | 'storage_upload_failed'
  | 'storage_download_failed'
  | 'storage_provider_unavailable'
  | 'storage_invalid_visibility'
  | 'storage_invalid_category'
  | 'storage_path_traversal_detected'
  | 'storage_metadata_invalid'
  | 'storage_auth_required';

export interface ParsedStorageError {
  code: StorageErrorCode | string;
  message: string;   // localised
  status?: number;
  details?: Record<string, unknown>;
}
```

---

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system — essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

---

### Property 1: Required headers are present on every authenticated request

*For any* authenticated API call — regardless of endpoint, HTTP method, or payload — the outgoing request must contain all of the following headers: `Authorization: Bearer <token>`, `X-Tenant-Id`, `X-Application-Code`, `X-Language`, and `Accept-Language`.

**Validates: Requirements 3.1, 3.2, 3.3, 3.4, 14.3, 16.1**

---

### Property 2: Mutating requests always carry an Idempotency-Key

*For any* request using HTTP method POST, PUT, PATCH, or DELETE, the `Idempotency-Key` header must be present and must be a valid UUID v4 string.

**Validates: Requirements 3.7, 8.4, 16.2**

---

### Property 3: Upload requests use multipart/form-data with Idempotency-Key

*For any* file upload operation, the HTTP request must use `multipart/form-data` as its content type and must include a non-empty `Idempotency-Key` header.

**Validates: Requirements 3.8, 8.3, 8.4, 16.2**

---

### Property 4: Download requests use blob response type

*For any* file download operation initiated by the client, the Axios request config must have `responseType` set to `'blob'`.

**Validates: Requirements 3.9, 10.1, 16.3**

---

### Property 5: Error parser maps all known storage error codes to non-empty messages

*For any* known `StorageErrorCode` value (all 16 codes listed in Requirement 13.1), the error parser must return a non-empty human-readable string in both Persian (`fa`) and English (`en`) languages.

**Validates: Requirements 13.1, 8.7, 8.8, 8.9, 16.4**

---

### Property 6: File list query always includes tenant_id and application_code

*For any* invocation of `useFiles` or `filesApi.list(...)`, the outgoing GET request to `/api/v1/files` must include `tenant_id` and `application_code` as query parameters with non-empty values.

**Validates: Requirements 5.2, 15.2, 16.5**

---

### Property 7: Tenant switch invalidates all tenant-scoped React Query cache

*For any* call to `setActiveTenant(id, name)`, all queries under the `['storage']` root key must be invalidated in the React Query cache, ensuring no stale cross-tenant data is displayed.

**Validates: Requirements 5.3, 14.4, 16.6**

---

### Property 8: No component renders storage_key or internal_path

*For any* `StorageFile` object rendered in any component (file list row, file details view, file preview, share dialog), neither the string `"storage_key"` nor any internal storage path field must appear anywhere in the rendered DOM output. Both fields must be absent simultaneously — rendering one while hiding the other is a violation.

**Validates: Requirements 6.7, 7.7, 9.6, 14.2, 16.7**

---

### Property 9: Deleted and quarantined files disable both download and preview together

*For any* `StorageFile` with `status === 'deleted'` or `status === 'quarantined'`, both the download action and the preview action must be disabled simultaneously. It is not acceptable for only one of the two to be disabled.

**Validates: Requirements 9.5, 10.4, 14.5, 16.8 (partial)**

---

### Property 10: Public visibility triggers a visible warning

*For any* `StorageFile` with `visibility === 'public'`, a visible warning indicator must be present in the rendered output notifying users that the file is accessible without authentication.

**Validates: Requirements 12.3, 14.6**

---

### Property 11: Delete action shows confirmation dialog before sending DELETE request

*For any* file, when the user clicks the delete action, a confirmation dialog must be displayed and the HTTP DELETE request to `/api/v1/files/{id}` must not be sent until the user explicitly confirms.

**Validates: Requirements 11.1, 16.8**

---

## Error Handling

### Error Flow

```mermaid
flowchart LR
    Request --> Interceptor["Response Interceptor"]
    Interceptor -- "200-299" --> Unwrap["unwrapEnvelope()"]
    Interceptor -- "401 + not retried" --> Refresh["Token Refresh"]
    Refresh -- "success" --> Retry["Retry original request"]
    Refresh -- "fail / no refresh token" --> ClearAuth["clearAuth() → /login"]
    Interceptor -- "403" --> Toast["toast.error(permission denied)"]
    Interceptor -- "4xx/5xx other" --> Parser["parseStorageError(error)"]
    Parser --> Throw["Promise.reject(ParsedStorageError)"]
```

### `parseStorageError` Strategy

```ts
// src/lib/error-parser.ts

export function parseStorageError(
  error: AxiosError | ApiError,
  lang: 'fa' | 'en' = resolveLanguage()
): ParsedStorageError {
  const code = (error as ApiError).code ?? extractCode(error);
  const status = (error as ApiError).status;
  const details = (error as ApiError).details;

  // Known code → localised message
  const message = storageErrorMessages[code as StorageErrorCode]?.[lang]
    ?? genericMessage(status, lang);

  return { code, message, status, details };
}
```

### Storage Error Message Map (excerpt)

| Code | Persian | English |
|---|---|---|
| `storage_file_not_found` | فایل مورد نظر یافت نشد | File not found |
| `storage_file_deleted` | این فایل حذف شده است | This file has been deleted |
| `storage_access_denied` | دسترسی غیرمجاز | Access denied |
| `storage_file_too_large` | حجم فایل از حد مجاز بیشتر است | File exceeds the maximum allowed size |
| `storage_invalid_file_type` | نوع فایل مجاز نیست | File type is not allowed |
| `storage_invalid_file_extension` | پسوند فایل مجاز نیست | File extension is not allowed |
| `storage_upload_failed` | بارگذاری فایل با خطا مواجه شد | File upload failed |
| `storage_download_failed` | دانلود فایل با خطا مواجه شد | File download failed |
| `storage_provider_unavailable` | سرویس ذخیره‌سازی در دسترس نیست | Storage provider is unavailable |
| `storage_path_traversal_detected` | درخواست غیرمجاز تشخیص داده شد | Unauthorized path detected |
| `storage_auth_required` | احراز هویت لازم است | Authentication required |

### Component-Level Error Handling

- **File list**: shows an `ErrorState` component with the parsed message and a retry button
- **Upload**: displays inline error below the form with the specific storage error message
- **Download**: `toast.error(parsedMessage)` via sonner
- **Delete**: `toast.error(parsedMessage)` if DELETE fails; dialog stays open
- **403 anywhere**: `toast.error(t('error.permissionDenied'))` — no redirect

### Security Sanitiser

The Axios response interceptor strips sensitive fields before returning:

```ts
function sanitiseFile(raw: Record<string, unknown>): StorageFile {
  // eslint-disable-next-line @typescript-eslint/no-unused-vars
  const { storage_key, storage_provider, internal_path, ...safe } = raw as StorageFile & {
    storage_key?: unknown;
    storage_provider?: unknown;
    internal_path?: unknown;
  };
  return safe as StorageFile;
}
```

This runs on every response that returns a `StorageFile` or `StorageFile[]`, ensuring no component can accidentally render internal fields.

---

## Testing Strategy

This feature uses a **dual testing approach**: property-based tests for universal correctness properties and example-based unit tests for specific behaviors.

### Technology

- **Test runner**: Vitest `^2.x` (matches auth-front `vitest.config.ts`)
- **Component testing**: `@testing-library/react` + `jsdom`
- **Assertions**: `@testing-library/jest-dom`
- **Property-based**: `fast-check` — chosen for TypeScript-first API and zero native dependencies
- **HTTP mocking**: `axios-mock-adapter` for interceptor tests; `msw` for component-level integration

### Configuration

`vitest.config.ts` mirrors auth-front exactly with one additional alias:

```ts
// vitest.config.ts
export default defineConfig({
  plugins: [react()],
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./src/__tests__/setup.ts'],
    include: ['src/**/*.{test,spec}.{ts,tsx}'],
  },
  resolve: { alias: { '@': path.resolve(__dirname, './src') } },
});
```

Property tests use a minimum of **100 runs** per property (fast-check default is 100). Each test file has a comment header referencing its design property.

### The 8 Required Tests

#### Test 1 — API client attaches all required headers
**File**: `src/__tests__/storage/api-client-headers.test.ts`  
**Type**: Property-based  
**Tag**: `Feature: storage-frontend-integration, Property 1: required headers on authenticated requests`

Uses `fast-check` to generate random endpoint paths and verify that for every call, the interceptor injects `Authorization`, `X-Tenant-Id`, `X-Application-Code`, `X-Language`, `Accept-Language`, `X-Request-Id`, `X-Correlation-Id`.

#### Test 2 — Upload uses multipart/form-data + Idempotency-Key
**File**: `src/__tests__/storage/upload-request.test.ts`  
**Type**: Example-based  
**Tag**: `Feature: storage-frontend-integration, Property 3: upload multipart + idempotency`

Mounts `FileUploadForm`, picks a file, submits; asserts captured request has `Content-Type: multipart/form-data` and a non-empty `Idempotency-Key`.

#### Test 3 — Download uses blob response type
**File**: `src/__tests__/storage/download-request.test.ts`  
**Type**: Example-based  
**Tag**: `Feature: storage-frontend-integration, Property 4: download blob response type`

Calls `filesApi.download(id)` with mocked Axios; asserts `responseType === 'blob'` in the captured config.

#### Test 4 — Error parser maps all storage error codes
**File**: `src/__tests__/storage/error-parser.test.ts`  
**Type**: Property-based  
**Tag**: `Feature: storage-frontend-integration, Property 5: error parser maps all known codes`

Uses `fast-check` with an `fc.constantFrom(...storageErrorCodes)` arbitrary. For each code and each language (`fa`, `en`), asserts the returned message is a non-empty string.

#### Test 5 — File list query includes tenant_id + application_code
**File**: `src/__tests__/storage/file-list-query.test.ts`  
**Type**: Example-based  
**Tag**: `Feature: storage-frontend-integration, Property 6: file list includes tenant_id + application_code`

Renders a wrapper with a mock QueryClient, sets active tenant, invokes `useFiles`; captures GET request to `/api/v1/files` and asserts query params include `tenant_id` and `application_code`.

#### Test 6 — Tenant switch invalidates file list cache
**File**: `src/__tests__/storage/tenant-switch-cache.test.ts`  
**Type**: Property-based  
**Tag**: `Feature: storage-frontend-integration, Property 7: tenant switch invalidates storage cache`

Uses `fast-check` to generate pairs of distinct tenant IDs. For each pair: populate cache with first tenant's queries, call `setActiveTenant(secondTenantId)`, assert `queryClient.getQueryCache().findAll({ queryKey: ['storage'] })` returns no active/stale data.

#### Test 7 — File details renders no storage_key or internal path
**File**: `src/__tests__/storage/file-details-security.test.tsx`  
**Type**: Property-based  
**Tag**: `Feature: storage-frontend-integration, Property 8: no storage_key or internal_path in DOM`

Uses `fast-check` to generate `StorageFile` arbitraries. For each generated file, renders `<FileDetails file={...} />` and asserts the rendered HTML does not contain the strings `"storage_key"` or `"internal_path"` or `"storage_provider"`.

#### Test 8 — Delete shows confirmation before sending DELETE request
**File**: `src/__tests__/storage/delete-confirmation.test.tsx`  
**Type**: Example-based  
**Tag**: `Feature: storage-frontend-integration, Property 11: delete confirmation before request`

Renders `<FileDetails>` with a mock `StorageFile`. Clicks the delete button. Asserts the confirmation dialog is visible. Asserts no DELETE request has been sent. Then confirms the dialog and asserts the DELETE request is sent.

### Unit Test Focus Areas

Beyond the 8 required tests, unit tests should cover:

- Login form validation (empty fields, invalid email)
- Tenant selector updates store and shows selected tenant name
- `FileStatusBadge` renders correct label and color variant for all 7 statuses
- `PublicVisibilityWarning` renders when `visibility === 'public'`, hidden otherwise
- Download + preview buttons are both disabled when `status === 'deleted'` or `'quarantined'`
- `formatFileSize` utility returns human-readable strings
- 401 interceptor calls refresh endpoint and retries original request
- 401 after failed refresh clears auth state and navigates to `/login`
- Share link form validation (expiry, max downloads range)

### Property Test Configuration

```ts
// fast-check configuration in each property test
fc.assert(
  fc.property(arbitrary, (input) => {
    // ... assertion
  }),
  { numRuns: 100, verbose: true }
);
```

Tags follow this format in test file comments:
```ts
/**
 * @feature storage-frontend-integration
 * @property 1
 * @description Required headers are present on every authenticated request
 */
```
