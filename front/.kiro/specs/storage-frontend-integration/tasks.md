# Implementation Plan: Storage Frontend Integration

## Overview

Build the MiniSource Storage frontend panel from scratch as a Next.js 15 App Router application. The implementation follows the auth-front reference conventions (TypeScript, Tailwind CSS, TanStack Query v5, Zustand v5, Axios, shadcn/ui) and connects exclusively through the API Gateway. Tasks are ordered so each step integrates with the previous one — no orphaned code.

---

## Tasks

- [x] 1. Project scaffold and tooling
  - Bootstrap a Next.js 15 App Router project with TypeScript, Tailwind CSS, and the auth-front vitest config
  - Install all required dependencies: `axios`, `@tanstack/react-query@^5`, `zustand@^5`, `shadcn/ui`, `fast-check`, `axios-mock-adapter`, `msw`, `@testing-library/react`, `@testing-library/jest-dom`, `vitest@^2`, `uuid`, `sonner`
  - Create `vitest.config.ts` mirroring auth-front (jsdom, globals, setupFiles, `@` alias)
  - Create `src/__tests__/setup.ts` (jest-dom matchers, global mocks)
  - Create directory skeleton: `src/api/`, `src/app/`, `src/components/`, `src/config/`, `src/hooks/`, `src/lib/`, `src/shared/`, `src/stores/`, `src/types/`, `src/__tests__/storage/`
  - _Requirements: 2.3, 16.1–16.8, 17.1, 17.2_

- [x] 2. Environment configuration
  - [x] 2.1 Create central config and constants files
    - Write `src/config/index.ts` exporting `GATEWAY_URL` (from `NEXT_PUBLIC_GATEWAY_URL`, default `http://127.0.0.1:9000/v1`), `AUTH_API_BASE_URL`, `APP_CODE` (from `NEXT_PUBLIC_APP_CODE`, default `storage-admin`)
    - Write `src/config/constants.ts` exporting `QUERY_KEYS` with the exact key hierarchy from the design
    - Create `.env.example` with all `NEXT_PUBLIC_*` variables, comments, and example values
    - _Requirements: 2.1, 2.2, 2.3, 2.5, 2.6, 14.7_

  - [x] 2.2 Create TypeScript types
    - Write `src/types/storage.ts` with all types from the design: `FileVisibility`, `FileStatus`, `StorageFile`, `FileFilter`, `FileResponse`, `FileListResponse`, `FolderResponse`, `ShareResponse`, `UploadSessionResponse`, `StorageUsageResponse`, `UploadFileRequest`, `CreateShareRequest`
    - Write `src/types/common.ts` with `TenantSummary` and base API types
    - Write `src/types/index.ts` re-exporting all types
    - _Requirements: 6.1, 6.6_

- [x] 3. API client with interceptors and security sanitiser
  - [x] 3.1 Implement Axios singleton with request interceptor
    - Write `src/lib/api-client.ts`: create the Axios instance pointing at `GATEWAY_URL`
    - Request interceptor: inject `Authorization`, `X-Tenant-Id`, `X-Application-Code`, `X-Language`, `Accept-Language`, `X-Request-Id` (UUID v4), `X-Correlation-Id` (UUID v4), and `Idempotency-Key` (UUID v4) on POST/PUT/PATCH/DELETE
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 3.14_

  - [x] 3.2 Implement response interceptor and security sanitiser
    - Response interceptor: unwrap `{ success, data }` envelope, strip `storage_key`, `storage_provider`, `internal_path` from any `StorageFile` or `StorageFile[]` via `sanitiseFile()`, handle 401 → refresh → retry, handle 401 after failed refresh → clear auth + redirect, handle 403 → toast permission denied
    - Write `sanitiseFile()` exactly as in the design (destructuring strip)
    - Write `src/lib/error-parser.ts` with `StorageErrorCode` union type, `ParsedStorageError` interface, and `parseStorageError()` function
    - _Requirements: 3.8, 3.9, 3.10, 3.11, 3.12, 3.13, 6.7, 14.1, 14.2_

  - [ ]* 3.3 Write property test — Property 1: required headers on every authenticated request
    - **Property 1: Required headers are present on every authenticated request**
    - **Validates: Requirements 3.1, 3.2, 3.3, 3.4, 14.3, 16.1**
    - File: `src/__tests__/storage/api-client-headers.test.ts`
    - Use `fast-check` with random endpoint paths; assert all 7 headers present per call

  - [ ]* 3.4 Write property test — Property 2: mutating requests carry Idempotency-Key
    - **Property 2: Mutating requests always carry an Idempotency-Key**
    - **Validates: Requirements 3.7, 8.4, 16.2**
    - Assert UUID v4 `Idempotency-Key` on POST, PUT, PATCH, DELETE; absent on GET/HEAD

  - [ ]* 3.5 Write property test — Property 5: error parser maps all known storage error codes
    - **Property 5: Error parser maps all known storage error codes to non-empty messages**
    - **Validates: Requirements 13.1, 8.7, 8.8, 8.9, 16.4**
    - File: `src/__tests__/storage/error-parser.test.ts`
    - Use `fc.constantFrom(...storageErrorCodes)` × `['fa', 'en']`; assert non-empty string

- [x] 4. Auth store, i18n, login page, and protected routes
  - [x] 4.1 Implement auth store and i18n provider
    - Write `src/stores/auth.store.ts` (same pattern as auth-front): `accessToken`, `refreshToken`, `user`, `setAuth`, `clearAuth`, persisted in localStorage
    - Write `src/stores/ui.store.ts`: language preference
    - Write `src/shared/i18n/language.ts`, `src/shared/i18n/LanguageProvider.tsx`, `src/shared/i18n/translations.ts` — include all 16 storage error codes + UI strings in both `fa` and `en`
    - _Requirements: 4.2, 4.3, 13.1, 13.2, 13.3, 13.4_

  - [x] 4.2 Implement login page and app layouts
    - Write `src/app/layout.tsx` (root layout with `QueryProvider`, `LanguageProvider`, `Toaster`)
    - Write `src/components/providers/index.tsx` wrapping TanStack Query + Zustand + i18n
    - Write `src/app/(auth)/login/page.tsx`: OTP + password login form, validation (empty fields, invalid format), auth store hydration on success
    - Write `src/app/(main)/layout.tsx` as auth guard: redirects to `/login` if no valid session
    - Write `src/app/page.tsx` redirecting to `/files`
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6_

- [x] 5. Tenant store and tenant selector UI
  - [x] 5.1 Implement tenant store
    - Write `src/stores/tenant.store.ts` with the exact interface from the design: `activeTenantId`, `activeTenantName`, `tenants`, `setActiveTenant`, `clearTenant`
    - `setActiveTenant` MUST call `queryClient.invalidateQueries({ queryKey: QUERY_KEYS.storage.all })`
    - Persist under `tenant-storage` in localStorage
    - _Requirements: 5.2, 5.3, 14.4_

  - [x] 5.2 Implement tenant selector UI and header
    - Write `src/components/layout/header.tsx`: user avatar/name, active tenant name, language toggle
    - Write `src/components/layout/sidebar.tsx`: navigation links
    - Write `src/components/layout/tenant-selector.tsx`: dropdown listing tenants, calls `setActiveTenant` on selection
    - Integrate header + sidebar into `src/app/(main)/layout.tsx`
    - _Requirements: 5.1, 5.4, 5.5, 4.6_

  - [ ]* 5.3 Write property test — Property 7: tenant switch invalidates storage cache
    - **Property 7: Tenant switch invalidates all tenant-scoped React Query cache**
    - **Validates: Requirements 5.3, 14.4, 16.6**
    - File: `src/__tests__/storage/tenant-switch-cache.test.ts`
    - Use `fast-check` with distinct tenant ID pairs; assert `['storage']` cache cleared after `setActiveTenant`

- [x] 6. Storage TypeScript types and API service functions
  - [x] 6.1 Implement API service files
    - Write `src/api/base.ts` (copied pattern from auth-front)
    - Write `src/api/services/files.ts`: `uploadFile`, `getFile`, `listFiles`, `downloadFile`, `deleteFile`, `updateFile` — all typed, all using `api-client`
    - Write `src/api/services/folders.ts`: `createFolder`, `listFolders`, `getFolder`, `deleteFolder`
    - Write `src/api/services/shares.ts`: `createShare`, `listShares`, `deleteShare`
    - Write `src/api/services/uploads.ts`: `createUploadSession`, `uploadChunk`, `completeUpload`
    - Write `src/api/index.ts` re-exporting all services
    - `downloadFile` MUST pass `responseType: 'blob'`; `uploadFile` MUST use `FormData`
    - _Requirements: 6.2, 6.3, 6.4, 6.5, 3.8, 3.9, 15.1, 15.2_

  - [ ]* 6.2 Write example test — Property 3: upload uses multipart/form-data + Idempotency-Key
    - **Property 3: Upload requests use multipart/form-data with Idempotency-Key**
    - **Validates: Requirements 3.8, 8.3, 8.4, 16.2**
    - File: `src/__tests__/storage/upload-request.test.ts`

  - [ ]* 6.3 Write example test — Property 4: download uses blob response type
    - **Property 4: Download requests use blob response type**
    - **Validates: Requirements 3.9, 10.1, 16.3**
    - File: `src/__tests__/storage/download-request.test.ts`
    - Call `filesApi.download(id)` with mocked Axios; assert `responseType === 'blob'`

- [x] 7. TanStack Query hooks
  - [x] 7.1 Implement query and mutation hooks
    - Write `src/hooks/use-auth.ts`: auth state helpers
    - Write `src/hooks/use-tenant.ts`: tenant state helpers and guard (prompt if no active tenant)
    - Write `src/hooks/use-files.ts`: `useFiles(filter)` query with `QUERY_KEYS.storage.files.list(filter)`, `useFile(id)` query; both MUST include `tenant_id` and `application_code` from active stores
    - Write `src/hooks/use-file-upload.ts`: mutation wrapping `filesApi.uploadFile`, Axios `onUploadProgress`, invalidate file list on success
    - Write `src/hooks/use-file-download.ts`: function triggering blob download + `Content-Disposition` filename extraction
    - _Requirements: 5.5, 8.5, 8.6, 5.3, 15.2_

  - [ ]* 7.2 Write example test — Property 6: file list query includes tenant_id + application_code
    - **Property 6: File list query always includes tenant_id and application_code**
    - **Validates: Requirements 5.2, 15.2, 16.5**
    - File: `src/__tests__/storage/file-list-query.test.ts`
    - Render wrapper with mock QueryClient + active tenant; assert GET `/api/v1/files` params contain `tenant_id` and `application_code`

- [x] 8. File list/explorer page
  - [x] 8.1 Implement file list table and filter components
    - Write `src/components/storage/file-status-badge.tsx`: correct label and color variant for all 7 `FileStatus` values
    - Write `src/components/storage/file-filters.tsx`: controlled filter form with all `FileFilter` fields (tenant, application_code, category, entity_type, entity_id, visibility, status, content_type, date range, search)
    - Write `src/components/storage/file-list-table.tsx`: sortable table with columns from Requirement 7.1, pagination controls, loading skeleton, empty state, error state
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7_

  - [x] 8.2 Implement file list page
    - Write `src/app/(main)/files/page.tsx`: compose `FileFilters` + `FileListTable`, wire `useFiles`, handle loading/empty/error states, pagination
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6_

- [ ] 9. File upload UI
  - [x] 9.1 Implement upload form component
    - Write `src/components/storage/file-upload-form.tsx`: file picker, category, entity_type, entity_id, visibility selector, metadata key-value editor
    - Client-side validation: required file, size limit, allowed extension list
    - Upload progress bar driven by `onUploadProgress` from `useFileUpload` hook
    - On success: invalidate file list query, show success toast
    - On failure: show inline error with parsed storage message (especially `storage_file_too_large`, `storage_invalid_file_type`, `storage_invalid_file_extension`)
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7, 8.8, 8.9_

  - [-] 9.2 Implement upload page
    - Write `src/app/(main)/files/upload/page.tsx`: embed `FileUploadForm`, back-navigation to file list
    - _Requirements: 8.1–8.9_

- [ ] 10. File details page and modal
  - [ ] 10.1 Implement file details component
    - Write `src/components/storage/file-preview.tsx`: inline image preview for `image/jpeg`, `image/png`, `image/webp`; PDF preview attempt for `application/pdf`
    - Write `src/components/storage/file-details.tsx`: all metadata fields from Req 9.1, action buttons (download, copy ID, delete), status badge, preview embed
    - Disable both download AND preview together when `status === 'deleted'` or `status === 'quarantined'`
    - MUST NOT render `storage_key`, `internal_path`, or `storage_provider` anywhere in the DOM
    - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 14.2, 14.5_

  - [~] 10.2 Implement file details page
    - Write `src/app/(main)/files/[id]/page.tsx`: fetch with `useFile(id)`, render `FileDetails`, loading/error states
    - _Requirements: 9.1–9.7_

  - [ ]* 10.3 Write property test — Property 8: no storage_key or internal_path in DOM
    - **Property 8: No component renders storage_key or internal_path**
    - **Validates: Requirements 6.7, 7.7, 9.6, 14.2, 16.7**
    - File: `src/__tests__/storage/file-details-security.test.tsx`
    - Use `fast-check` to generate `StorageFile` arbitraries; render `<FileDetails>`; assert rendered HTML contains neither `"storage_key"` nor `"internal_path"` nor `"storage_provider"`

  - [ ]* 10.4 Write unit tests — Property 9: deleted/quarantined files disable download and preview together
    - **Property 9: Deleted and quarantined files disable both download and preview together**
    - **Validates: Requirements 9.5, 10.4, 14.5, 16.8 (partial)**
    - Assert both buttons disabled simultaneously for `status === 'deleted'` and `status === 'quarantined'`

- [ ] 11. Download and preview
  - [~] 11.1 Implement download handler
    - In `src/hooks/use-file-download.ts`: call `filesApi.downloadFile(id)` (blob), parse `Content-Disposition` for filename, trigger browser save via object URL + `<a>` click
    - Guard: if `status === 'deleted'` or `status === 'quarantined'`, reject with parsed error message before making the request
    - On 403: display `storage_access_denied` toast
    - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5_

- [ ] 12. Delete and restore
  - [~] 12.1 Implement delete confirmation dialog
    - Write `src/components/storage/delete-confirm-dialog.tsx`: shows filename + warning, Confirm/Cancel buttons; Confirm sends DELETE to `/api/v1/files/{id}`; Cancel dismisses without any network call
    - On success: update displayed status to `deleted`, invalidate file list query, close dialog
    - On failure: show toast with parsed error message, keep dialog open
    - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.6_

  - [~] 12.2 Implement restore action
    - Add restore button in `FileDetails` visible when `status === 'deleted'`; wire to restore API call; invalidate queries on success
    - _Requirements: 11.5_

  - [ ]* 12.3 Write example test — Property 11: delete shows confirmation before sending DELETE request
    - **Property 11: Delete action shows confirmation dialog before sending DELETE request**
    - **Validates: Requirements 11.1, 16.8**
    - File: `src/__tests__/storage/delete-confirmation.test.tsx`
    - Render `<FileDetails>` with mock file; click delete; assert dialog visible and no DELETE sent; confirm dialog; assert DELETE sent

- [ ] 13. Share links UI
  - [~] 13.1 Implement public visibility warning
    - Write `src/components/storage/public-visibility-warning.tsx`: renders warning banner when `visibility === 'public'`, hidden otherwise
    - _Requirements: 12.3, 14.6_

  - [~] 13.2 Implement share link form and list
    - Write `src/components/storage/share-link-form.tsx`: expiration time selector, max downloads (validated range), optional password, allow preview toggle; on submit call `sharesApi.createShare`; display generated URL with copy button
    - List existing share links in `FileDetails` using `useQuery` on `QUERY_KEYS.storage.files.shares(id)`
    - On share deletion: invalidate shares query
    - _Requirements: 12.1, 12.2, 12.4, 12.5_

- [ ] 14. Error handling and i18n wiring
  - [~] 14.1 Wire error handling and toasts throughout components
    - Ensure every component that calls an API surfaces parsed error messages via `parseStorageError` + `toast.error`
    - Verify `storageErrorMessages` map in `translations.ts` covers all 16 codes in both `fa` and `en` (non-empty strings)
    - Generic fallback: display HTTP status code when code is unknown (Requirement 13.3)
    - Verify `X-Language` + `Accept-Language` headers are always sent (Requirement 13.4)
    - _Requirements: 13.1, 13.2, 13.3, 13.4_

- [ ] 15. Security review
  - [~] 15.1 Verify sanitiser and security constraints in code
    - Confirm `sanitiseFile()` is called on every response path returning `StorageFile` or `StorageFile[]`
    - Confirm no `storage_key`, `internal_path`, or `storage_provider` string appears in any component JSX or template
    - Confirm no `NEXT_PUBLIC_`-less env vars are referenced in client-side code
    - Confirm quarantined/deleted files disable download and preview together in all locations (list, detail, preview)
    - _Requirements: 14.1, 14.2, 14.3, 14.5, 14.6, 14.7_

- [ ] 16. Automated tests — all 8 required tests + unit tests
  - [~] 16.1 Verify all 8 required test files exist and pass
    - Confirm `api-client-headers.test.ts`, `upload-request.test.ts`, `download-request.test.ts`, `error-parser.test.ts`, `file-list-query.test.ts`, `tenant-switch-cache.test.ts`, `file-details-security.test.tsx`, `delete-confirmation.test.tsx` all exist
    - Run `vitest --run` and fix any failures
    - _Requirements: 16.1–16.8_

  - [ ]* 16.2 Write additional unit tests for uncovered scenarios
    - Login form validation (empty fields, invalid email format)
    - Tenant selector updates store and shows selected tenant name
    - `FileStatusBadge` renders correct label + variant for all 7 statuses
    - `PublicVisibilityWarning` renders when `visibility === 'public'`, hidden otherwise
    - `formatFileSize` utility returns human-readable strings
    - 401 interceptor calls refresh and retries original request
    - 401 after failed refresh clears auth state and navigates to `/login`
    - Share link form validates expiry and max-downloads range
    - _Requirements: 4.1, 5.1, 7.1, 9.7, 12.3, 3.10, 3.11, 12.1_

- [~] 17. Checkpoint — ensure all tests pass
  - Run `vitest --run`; all required tests (Tasks 3.3–3.5, 5.3, 6.2–6.3, 7.2, 10.3–10.4, 12.3) must pass.
  - Fix any TypeScript errors: `tsc --noEmit`.
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 18. Documentation
  - [~] 18.1 Create discovery and config documentation
    - Write `docs/storage-front-discovery.md`: framework, language, package manager, routing, state management, API client, auth/token storage, tenant handling, i18n, pages/components inventory, environment files, gaps, risks, known lint/typecheck failures
    - Write `docs/storage-front-config.md`: all env vars with purpose + defaults, required Gateway routes for storage (`/api/v1/files`, `/api/v1/folders`, `/api/v1/shares`, `/api/v1/uploads`, `/share/:token`), notes on missing/misconfigured routes
    - _Requirements: 1.1, 1.2, 1.3, 2.4, 15.3, 15.4, 17.3, 17.4_

  - [~] 18.2 Update README and .env.example
    - Update `README.md` with project overview, setup instructions, env var table, npm scripts, and architecture notes
    - Finalize `.env.example` with all required variables, comments, and example values
    - _Requirements: 17.1, 17.2_

- [~] 19. Final lint, typecheck, and build verification
  - Run `next lint`; fix all errors (document remaining warnings in discovery doc)
  - Run `tsc --noEmit`; fix all type errors
  - Run `next build`; confirm successful production build
  - _Requirements: 17.5_

---

## Notes

- Tasks marked with `*` are optional and can be skipped for a faster MVP
- All 8 required test files (Tasks 3.3, 3.4, 3.5, 5.3, 6.2, 6.3, 7.2, 10.3, 12.3) map 1-to-1 with the 8 acceptance criteria in Requirement 16
- The design's 11 correctness properties are covered by test sub-tasks; properties 9, 10, 11 are tested in Tasks 10.4, 13.1, and 12.3 respectively
- `sanitiseFile()` is the single choke-point for security — all response paths must flow through it
- Never call the Storage Backend directly — all requests go through `NEXT_PUBLIC_GATEWAY_URL`
- Checkpoints (Tasks 17, 19) validate incremental correctness before shipping

---

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["2.1", "2.2"] },
    { "id": 1, "tasks": ["3.1"] },
    { "id": 2, "tasks": ["3.2", "4.1"] },
    { "id": 3, "tasks": ["3.3", "3.4", "3.5", "4.2", "5.1"] },
    { "id": 4, "tasks": ["5.2", "5.3", "6.1"] },
    { "id": 5, "tasks": ["6.2", "6.3", "7.1"] },
    { "id": 6, "tasks": ["7.2", "8.1"] },
    { "id": 7, "tasks": ["8.2", "9.1"] },
    { "id": 8, "tasks": ["9.2", "10.1"] },
    { "id": 9, "tasks": ["10.2", "10.3", "10.4", "11.1"] },
    { "id": 10, "tasks": ["12.1", "13.1"] },
    { "id": 11, "tasks": ["12.2", "12.3", "13.2"] },
    { "id": 12, "tasks": ["14.1"] },
    { "id": 13, "tasks": ["15.1"] },
    { "id": 14, "tasks": ["16.1", "16.2"] },
    { "id": 15, "tasks": ["18.1", "18.2"] }
  ]
}
```
