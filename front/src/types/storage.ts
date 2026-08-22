// ── Enumerations ──────────────────────────────────────────────────────────────

export type FileVisibility = 'private' | 'tenant' | 'public'

export type FileStatus =
  | 'uploading'
  | 'uploaded'
  | 'processing'
  | 'available'
  | 'failed'
  | 'deleted'
  | 'quarantined'

// ── Primary resource ──────────────────────────────────────────────────────────

/**
 * StorageFile as returned by the API client after normalisation.
 * storage_key, storage_provider, internal_path, object_key, and path
 * are NEVER included — stripped by the mapper/sanitiser.
 */
export interface StorageFile {
  id: string
  tenant_id: string
  application_code: string
  owner_user_id?: string | null
  created_by_user_id?: string | null

  original_file_name: string
  safe_file_name?: string
  content_type: string
  extension?: string
  size_bytes: number

  visibility: FileVisibility
  category?: string | null
  entity_type?: string | null
  entity_id?: string | null

  status: FileStatus
  metadata?: Record<string, string>

  created_at: string
  updated_at?: string
  deleted_at?: string | null

  download_url?: string
  checksum?: string
}

// ── Query / filter ────────────────────────────────────────────────────────────

export interface FileFilter {
  tenant_id?: string
  application_code?: string
  owner_user_id?: string
  category?: string
  entity_type?: string
  entity_id?: string
  visibility?: FileVisibility
  status?: FileStatus
  content_type?: string
  /** Backend query param: mime_type */
  mime_type?: string
  from?: string
  to?: string
  from_date?: string
  to_date?: string
  cursor?: string
  page?: number
  limit?: number
  page_size?: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
  /** Frontend search; mapped to backend `name` query */
  search?: string
  folder_id?: string
}

/** Alias used by API layer */
export type FileListFilters = FileFilter

// ── API response shapes ───────────────────────────────────────────────────────

export interface FileResponse {
  data: StorageFile
  message?: string
  success: boolean
}

export interface FileListResponse {
  data: StorageFile[]
  meta: {
    page: number
    page_size: number
    total: number
    total_pages: number
  }
  success: boolean
}

export interface FolderResponse {
  id: string
  tenant_id: string
  application_code?: string
  name: string
  parent_id?: string
  created_at: string
  updated_at?: string
}

export interface ShareResponse {
  id: string
  file_id: string
  token: string
  url: string
  expires_at?: string
  max_downloads?: number
  download_count: number
  allow_preview: boolean
  password_protected: boolean
  created_at: string
}

export interface UploadSessionResponse {
  session_id: string
  upload_url?: string
  expires_at?: string
  id?: string
}

export interface StorageUsageResponse {
  tenant_id: string
  total_bytes: number
  file_count: number
  by_status?: Record<string, number>
  by_visibility?: Record<string, number>
  used_bytes?: number
  max_bytes?: number
  usage_percentage?: number
}

// ── Upload / request DTOs ─────────────────────────────────────────────────────

export interface UploadFileRequest {
  file: File
  category?: string
  entity_type?: string
  entity_id?: string
  visibility?: FileVisibility
  metadata?: Record<string, string>
  folder_id?: string
}

export interface CreateShareRequest {
  file_id: string
  expires_in_hours?: number
  max_downloads?: number
  password?: string
  allow_preview?: boolean
}

export interface CreateSignedUrlInput {
  expires_seconds?: number
}

export interface SignedUrlResponse {
  url: string
  expires: number
}

export interface RequestOptions {
  idempotencyKey?: string
  signal?: AbortSignal
}
