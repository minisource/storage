# Requirements Document

## Introduction

این سند نیازمندی‌های پنل فرانت‌اند مدیریت فایل سرویس MiniSource Storage را تعریف می‌کند. هدف ساخت یک پنل ادمین/فرانت tenant-aware است که از طریق Gateway به بک‌اند Storage متصل می‌شود و تمام عملیات‌های آپلود، مدیریت، دانلود، و نمایش فایل‌ها را پشتیبانی می‌کند.

This is a complete audit, refactor, and build-out of the MiniSource Storage frontend panel — starting from an empty directory. The reference implementation is the MiniSource Auth frontend (Next.js 15, TypeScript, Tailwind CSS, TanStack Query v5, Zustand v5, Axios, shadcn/ui). The frontend must connect to the Storage backend via the API Gateway and support the full file management lifecycle: upload, list, view details, download, preview, delete, restore, and share.

**Gateway routes for Storage:**
- `/api/v1/files` → Storage Service (authenticated)
- `/api/v1/folders` → Storage Service (authenticated)
- `/api/v1/shares` → Storage Service (authenticated)
- `/api/v1/uploads` → Storage Service (authenticated)
- `/share/:token` → Storage Service (public)

## Glossary

- **Storage_Frontend**: The MiniSource Storage admin/tenant panel frontend application
- **Gateway**: The API gateway running at `http://127.0.0.1:9000` that proxies all service calls
- **Auth_Service**: The authentication service running at `http://127.0.0.1:9001`
- **Storage_Backend**: The file storage backend service running at `http://127.0.0.1:5004`
- **API_Client**: The shared HTTP client layer for communicating with the Gateway
- **Tenant**: An organization or tenancy unit that owns its own scoped data
- **Application_Code**: The application identifier sent as `X-Application-Code` header (default: `storage-admin`)
- **Tenant_Context**: The active tenant state whose ID is sent in `X-Tenant-Id` header
- **FileVisibility**: Access level of a file: `private`, `tenant`, or `public`
- **FileStatus**: Lifecycle state of a file: `uploading`, `uploaded`, `processing`, `available`, `failed`, `deleted`, `quarantined`
- **Idempotency_Key**: A unique key sent as `Idempotency-Key` header on mutating requests to prevent duplicates
- **Access_Token**: JWT bearer token for user authentication
- **StorageFile**: The TypeScript type representing a file resource returned from the Storage API

## Requirements

### Requirement 1: Project Discovery and Documentation

**User Story:** As a developer, I want a complete discovery document for the project, so that I can perform the audit and refactor with full context.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL create a discovery document at `docs/storage-front-discovery.md` documenting: framework, language, package manager, routing, state management, API client, auth/token storage, tenant handling, i18n support, existing pages/components, environment files, gaps, and risks.
2. WHEN the Storage Backend Swagger/OpenAPI is available, THE Storage_Frontend SHALL document all API endpoints (upload, metadata, download, list, delete, restore, share) with their required headers and error shapes in the discovery document.
3. THE Storage_Frontend SHALL document the Gateway routes that proxy storage requests and note any missing or misconfigured routes.

---

### Requirement 2: Environment and Gateway Configuration

**User Story:** As a system administrator, I want all API base URLs to be read from environment variables, so that I can configure different environments without changing source code.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL read the Gateway base URL from environment variable `NEXT_PUBLIC_GATEWAY_URL` with default value `http://127.0.0.1:9000/v1`.
2. THE Storage_Frontend SHALL read the Auth service base URL from environment variable `NEXT_PUBLIC_AUTH_API_BASE_URL` with default value `http://127.0.0.1:9001/v1`.
3. THE Storage_Frontend SHALL provide a `.env.example` file containing all required environment variables with example values and documentation comments.
4. THE Storage_Frontend SHALL create a `docs/storage-front-config.md` documenting all environment variables, their purpose, and default values.
5. IF `NEXT_PUBLIC_GATEWAY_URL` is not set, THEN THE Storage_Frontend SHALL use `http://127.0.0.1:9000/v1` as the default base URL defined in a central configuration file.
6. THE Storage_Frontend SHALL NOT hardcode any backend URL directly in API call sites; all URLs SHALL be referenced via a central configuration object populated from environment variables with allowed fallback defaults.

---

### Requirement 3: Shared API Client Layer

**User Story:** As a developer, I want a shared API client that automatically adds all required headers to every request, so that I don't repeat header logic across API calls.

#### Acceptance Criteria

1. THE API_Client SHALL attach an `Authorization: Bearer <access_token>` header to every authenticated request.
2. THE API_Client SHALL attach an `X-Tenant-Id: <tenant_id>` header to every tenant-scoped request when an active tenant is selected.
3. THE API_Client SHALL attach an `X-Application-Code: storage-admin` header to every request (value configurable from env `NEXT_PUBLIC_APP_CODE`).
4. THE API_Client SHALL attach `X-Language` and `Accept-Language` headers reflecting the current UI language.
5. THE API_Client SHALL generate and attach a unique `X-Request-Id` header (UUID v4) for every request.
6. THE API_Client SHALL attach an `X-Correlation-Id` header for request tracing.
7. WHEN performing a mutating operation (POST, PUT, PATCH, DELETE), THE API_Client SHALL support attaching an `Idempotency-Key` header.
8. THE API_Client SHALL support `multipart/form-data` content type for file upload requests.
9. THE API_Client SHALL support binary/blob response type for file download requests.
10. WHEN the server returns HTTP 401, THE API_Client SHALL attempt to refresh the access token using the Auth service refresh endpoint once before redirecting to login.
11. WHEN the server returns HTTP 401 AND (token refresh fails OR the refresh token is absent), THE API_Client SHALL clear the auth state and redirect to the login page.
12. THE API_Client SHALL parse structured error responses and extract `message`, `code`, and `details` fields from the response body.
13. WHEN the server returns HTTP 403, THE API_Client SHALL display a permission-denied notification without redirecting to login.
14. THE API_Client SHALL NOT send service tokens, client secrets, or internal keys in request headers from the browser.

---

### Requirement 4: Authentication Integration

**User Story:** As a user, I want to log in with my existing account and have my session persisted, so that I don't need to re-authenticate on every visit.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL provide a login page that supports both OTP-based and password-based authentication matching the Auth service API.
2. WHEN a user successfully authenticates, THE Storage_Frontend SHALL persist the access token and refresh token in localStorage or sessionStorage based on the "remember me" preference.
3. WHEN the page loads, THE Storage_Frontend SHALL restore the authentication state from persisted storage and fetch the current user profile if a valid token exists.
4. THE Storage_Frontend SHALL provide a logout action that clears the auth state, invalidates all React Query cache entries, and redirects to the login page.
5. WHEN a user navigates to a protected route without a valid session, THE Storage_Frontend SHALL redirect to the login page.
6. THE Storage_Frontend SHALL display the current user's name and avatar in the application header.

---

### Requirement 5: Tenant and Application Context Management

**User Story:** As a multi-tenant user, I want to select the active tenant and be sure that each tenant's data is isolated, so that I never see data from a different tenant.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL provide a tenant selector UI component in the header or sidebar showing the list of available tenants.
2. WHEN a tenant is selected, THE Storage_Frontend SHALL persist the active tenant ID and include it in the `X-Tenant-Id` header of all subsequent tenant-scoped requests, including requests made using previously persisted tenant IDs before explicit selection.
3. WHEN the active tenant changes, THE Storage_Frontend SHALL invalidate all file list and folder list queries to prevent displaying stale cross-tenant data.
4. THE Storage_Frontend SHALL display the name of the currently active tenant in the header.
5. IF no tenant is selected and the user accesses a tenant-scoped page, THEN THE Storage_Frontend SHALL prompt the user to select a tenant before loading data.
6. WHERE admin users are present, THE Storage_Frontend SHALL support filtering resources by `application_code`.

---

### Requirement 6: Storage API Types and Functions

**User Story:** As a developer, I want all Storage API functions and DTOs defined with TypeScript types, so that runtime errors caused by incorrect data shapes are caught at compile time.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL define TypeScript types: `StorageFile`, `FileVisibility`, `FileStatus`, `FileResponse`, `FileFilter`, `FolderResponse`, `ShareResponse`, `UploadSessionResponse`, `StorageUsageResponse`.
2. THE Storage_Frontend SHALL implement typed API functions: `uploadFile`, `getFile`, `listFiles`, `downloadFile`, `deleteFile`, `updateFile`.
3. THE Storage_Frontend SHALL implement typed API functions: `createFolder`, `listFolders`, `getFolder`, `deleteFolder`.
4. THE Storage_Frontend SHALL implement typed API functions: `createShare`, `listShares`, `deleteShare`.
5. WHERE the backend supports it, THE Storage_Frontend SHALL implement `createUploadSession`, `uploadChunk`, `completeUpload` for chunked uploads; partial implementation is acceptable when full backend support is unavailable, and existing implementations SHALL be retained even if backend support is later removed.
6. THE `FileFilter` type SHALL include fields: `tenant_id`, `application_code`, `category`, `entity_type`, `entity_id`, `visibility`, `status`, `mime_type`, `from_date`, `to_date`, `page`, `page_size`, `sort_by`, `sort_order`.
7. THE Storage_Frontend SHALL NOT expose `storage_key` or `storage_provider` internal fields to normal users in any UI component.

---

### Requirement 7: File List Explorer UI

**User Story:** As an admin, I want to see a complete filtered and paginated list of files for a tenant, so that I can manage files efficiently.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL display a file list page showing files with columns: filename, content type, size (human-readable), category, entity type/id, visibility, status, created date, owner.
2. THE Storage_Frontend SHALL provide filter controls for: tenant, application_code, category, entity_type, entity_id, visibility, status, content_type, date range, and text search.
3. THE Storage_Frontend SHALL implement pagination for the file list with page number and page size controls.
4. WHEN the file list is loading, THE Storage_Frontend SHALL display a loading skeleton or spinner.
5. WHEN the file list is empty, THE Storage_Frontend SHALL display an informative empty state message.
6. WHEN an error occurs while fetching the file list, THE Storage_Frontend SHALL display the error state even when the list is also empty, prioritizing the error state over the empty state.
7. THE Storage_Frontend SHALL NOT display the `storage_key` or internal file path column in the file list table.

---

### Requirement 8: File Upload UI

**User Story:** As a user, I want to upload files with proper validation, so that invalid files are rejected before upload begins.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL provide a file upload UI with: file picker, category input, entity_type input, entity_id input, visibility selector, metadata key/value editor.
2. WHEN a file is selected for upload, THE Storage_Frontend SHALL validate: required file present, file size within maximum limit, file extension in allowed list.
3. WHEN uploading a file, THE Storage_Frontend SHALL send the request as `multipart/form-data` to the storage files endpoint.
4. WHEN uploading a file, THE Storage_Frontend SHALL include an `Idempotency-Key` header to prevent duplicate submissions.
5. THE Storage_Frontend SHALL display an upload progress indicator showing upload completion percentage.
6. WHEN upload completes successfully, THE Storage_Frontend SHALL invalidate the file list query to reflect the new file.
7. WHEN upload fails, THE Storage_Frontend SHALL display an error message with the specific failure reason from the backend.
8. IF the backend returns `storage_file_too_large`, THEN THE Storage_Frontend SHALL display a human-readable message indicating the file exceeds the size limit.
9. IF the backend returns `storage_invalid_file_type` or `storage_invalid_file_extension`, THEN THE Storage_Frontend SHALL display a human-readable message indicating the file type is not allowed.

---

### Requirement 9: File Details Page and Modal

**User Story:** As a user, I want to view complete file details and take actions on a file, so that file management is efficient.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL display a file details page or modal showing: file id, tenant id, application code, original filename, content type, size (formatted), visibility, category, entity_type, entity_id, status, metadata, timestamps (created/updated), owner.
2. THE Storage_Frontend SHALL provide action buttons in the file details view: download, copy file id to clipboard, delete.
3. WHEN the file MIME type is `image/jpeg`, `image/png`, or `image/webp`, THE Storage_Frontend SHALL display an inline image preview.
4. WHERE PDF preview is configured, THE Storage_Frontend SHALL attempt to render a preview for `application/pdf` files, but preview failure due to file corruption, security restrictions, or processing errors is acceptable.
5. WHEN the file status is `deleted` or `quarantined`, THE Storage_Frontend SHALL disable both the download and preview actions together and show a status badge.
6. THE Storage_Frontend SHALL NOT display `storage_key`, internal storage path, or provider configuration details in the file details view to normal users.
7. THE Storage_Frontend SHALL display a status badge for all files regardless of status (active, deleted, quarantined, processing, etc.).

---

### Requirement 10: File Download

**User Story:** As a user, I want to download files securely, so that I can access the stored content.

#### Acceptance Criteria

1. WHEN a user initiates a download, THE Storage_Frontend SHALL send an authenticated GET request to `/api/v1/files/{id}/download` with the response type set to blob.
2. WHEN the download response is received, THE Storage_Frontend SHALL trigger a browser file-save using the filename from `Content-Disposition` header or the original filename.
3. WHEN downloading a private file, THE API_Client SHALL include the Bearer token in the Authorization header of the download request.
4. WHEN the file status is `deleted` or `quarantined`, THE Storage_Frontend SHALL prevent the download request and display an error message.
5. IF the server returns HTTP 403 on a download request, THEN THE Storage_Frontend SHALL display a `storage_access_denied` error message.

---

### Requirement 11: Delete and Restore

**User Story:** As an admin, I want to delete files with prior confirmation and optionally restore them, so that accidental deletions are prevented.

#### Acceptance Criteria

1. WHEN a user initiates a delete action, THE Storage_Frontend SHALL display a confirmation dialog showing the filename and a warning about the consequence of deletion.
2. WHEN the user confirms deletion, THE Storage_Frontend SHALL send the DELETE request to `/api/v1/files/{id}`.
3. WHEN a soft-delete response is received, THE Storage_Frontend SHALL update the displayed file status to `deleted`.
4. WHEN deletion completes successfully, THE Storage_Frontend SHALL invalidate the file list query.
5. WHERE the backend supports restore, THE Storage_Frontend SHALL provide a restore action for deleted files.
6. WHEN deletion fails, THE Storage_Frontend SHALL display the backend error mapped to a user-friendly message.

---

### Requirement 12: Share Links

**User Story:** As a user, I want to create public share links for files, so that I can share files with others without requiring authentication.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL provide a create share link form with fields: expiration time selector, max downloads, optional password, allow preview toggle.
2. WHEN a share link is created, THE Storage_Frontend SHALL display the generated share URL with a copy-to-clipboard button.
3. WHEN a file has `public` visibility, THE Storage_Frontend SHALL display a warning that the file is accessible without authentication, regardless of when the file became public.
4. THE Storage_Frontend SHALL list existing share links for a file in the file details view.
5. WHEN a share link is deactivated or deleted, THE Storage_Frontend SHALL invalidate the shares list query.

---

### Requirement 13: Error Handling and Internationalization

**User Story:** As a user, I want to see understandable error messages in Persian and English, so that I can understand what went wrong.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL map the following backend error codes to human-readable Persian and English messages: `storage_file_not_found`, `storage_file_deleted`, `storage_access_denied`, `storage_tenant_required`, `storage_application_required`, `storage_invalid_file_type`, `storage_invalid_file_extension`, `storage_file_too_large`, `storage_upload_failed`, `storage_download_failed`, `storage_provider_unavailable`, `storage_invalid_visibility`, `storage_invalid_category`, `storage_path_traversal_detected`, `storage_metadata_invalid`, `storage_auth_required`.
2. THE Storage_Frontend SHALL support Persian (fa) and English (en) languages via an i18n message map.
3. WHEN an unknown backend error occurs, THE Storage_Frontend SHALL display a generic error message including the HTTP status code.
4. THE Storage_Frontend SHALL send `X-Language` and `Accept-Language` headers matching the current UI language to all API requests.

---

### Requirement 14: Security Review

**User Story:** As a security officer, I want to ensure the frontend does not expose sensitive information to users, so that data leaks are prevented.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL NOT include service tokens, client secrets, or internal credentials in any source file committed to the repository.
2. THE Storage_Frontend SHALL NOT display the `storage_key` or internal filesystem path of any file to normal users in any UI component; both fields must be hidden simultaneously — rendering one while hiding the other is a violation. This is a global restriction that applies regardless of who is currently viewing the interface.
3. WHEN downloading a private file, THE Storage_Frontend SHALL require a valid Authorization header in the download request.
4. WHEN a tenant switch occurs, THE Storage_Frontend SHALL clear all tenant-scoped React Query cache entries to prevent stale cross-tenant data display.
5. THE Storage_Frontend SHALL disable both the download and preview actions together (not independently) for files with `quarantined` or `deleted` status.
6. WHEN a file has `public` visibility, THE Storage_Frontend SHALL show a visible warning indicating the file is publicly accessible without authentication.
7. THE Storage_Frontend SHALL NOT expose environment variables that do not start with `NEXT_PUBLIC_` in client-side code.

---

### Requirement 15: Gateway Compatibility

**User Story:** As a system architect, I want all frontend requests to pass through the Gateway, so that authentication, rate limiting, and tracing are applied consistently.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL route all storage API requests through the Gateway base URL configured in `NEXT_PUBLIC_GATEWAY_URL`.
2. THE Storage_Frontend SHALL use path prefixes `/api/v1/files`, `/api/v1/folders`, `/api/v1/shares`, `/api/v1/uploads` for all storage operations via the Gateway; these same path prefixes SHALL NOT be used to bypass the Gateway by sending requests directly to the Storage Backend.
3. THE Storage_Frontend SHALL document the required Gateway routes for storage in `docs/storage-front-config.md`.
4. WHEN the Gateway does not have storage routes configured, THE Storage_Frontend documentation SHALL describe the missing routes and their required configuration.
5. THE Storage_Frontend SHALL NOT directly call the Storage Backend bypassing the Gateway for any user-facing operations.

---

### Requirement 16: Automated Tests

**User Story:** As a developer, I want automated tests for critical frontend components, so that regressions are detected quickly.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL include a test verifying the API client attaches all required headers (`Authorization`, `X-Tenant-Id`, `X-Application-Code`, `X-Language`, `Accept-Language`, `X-Request-Id`) to authenticated requests.
2. THE Storage_Frontend SHALL include a test verifying file upload requests use `multipart/form-data` content type and include an `Idempotency-Key` header.
3. THE Storage_Frontend SHALL include a test verifying file download requests use blob response type.
4. THE Storage_Frontend SHALL include a test verifying the error parser maps storage error codes to user-friendly messages.
5. THE Storage_Frontend SHALL include a test verifying the file list query includes `tenant_id` and `application_code` in request parameters.
6. THE Storage_Frontend SHALL include a test verifying that switching the active tenant invalidates the file list React Query cache.
7. THE Storage_Frontend SHALL include a test verifying the file details component does NOT render `storage_key` or internal storage path fields; both must be absent from rendered output simultaneously.
8. THE Storage_Frontend SHALL include a test verifying the delete action shows a confirmation dialog before sending the DELETE request.

---

### Requirement 17: Final Documentation

**User Story:** As a new developer, I want comprehensive documentation of the project, so that I can get started quickly.

#### Acceptance Criteria

1. THE Storage_Frontend SHALL provide an updated `README.md` with: project overview, setup instructions, environment variable documentation, available npm scripts, and architecture notes.
2. THE Storage_Frontend SHALL provide a `.env.example` file with all required environment variables documented with comments.
3. THE Storage_Frontend SHALL provide a `docs/storage-front-discovery.md` discovery report documenting the project audit results.
4. THE Storage_Frontend SHALL provide a `docs/storage-front-config.md` configuration guide documenting environment variables and Gateway route requirements.
5. WHEN lint, typecheck, and build commands are run, THE Storage_Frontend SHALL either pass without errors or document all known failures (including lint and typecheck failures even when build succeeds) with explanations in the discovery document.
