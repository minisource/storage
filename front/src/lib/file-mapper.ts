/**
 * Map backend Storage FileResponse fields onto the frontend StorageFile DTO.
 * Also strips internal/sensitive fields that must never reach the UI.
 */

import type { FileStatus, FileVisibility, StorageFile } from '@/types/storage'

const INTERNAL_KEYS = [
  'storage_key',
  'storage_provider',
  'internal_path',
  'object_key',
  'path', // storage-relative path — not for normal users
] as const

function asString(value: unknown, fallback = ''): string {
  if (value == null) return fallback
  return String(value)
}

function asOptionalString(value: unknown): string | undefined {
  if (value == null || value === '') return undefined
  return String(value)
}

function asNumber(value: unknown, fallback = 0): number {
  const n = Number(value)
  return Number.isFinite(n) ? n : fallback
}

function mapVisibility(raw: Record<string, unknown>): FileVisibility {
  const v = raw.visibility
  if (v === 'private' || v === 'tenant' || v === 'public') return v
  if (raw.is_public === true) return 'public'
  return 'private'
}

function mapStatus(raw: Record<string, unknown>): FileStatus {
  const s = raw.status
  const allowed: FileStatus[] = [
    'uploading',
    'uploaded',
    'processing',
    'available',
    'failed',
    'deleted',
    'quarantined',
  ]
  if (typeof s === 'string' && (allowed as string[]).includes(s)) {
    return s as FileStatus
  }
  return 'available'
}

/**
 * Strip sensitive internal fields from any object (shallow).
 */
export function stripInternalFileFields<T extends Record<string, unknown>>(raw: T): Omit<T, (typeof INTERNAL_KEYS)[number]> {
  const copy = { ...raw }
  for (const key of INTERNAL_KEYS) {
    delete copy[key]
  }
  return copy
}

/**
 * Normalise a single backend file object into StorageFile.
 */
export function normalizeStorageFile(raw: unknown): StorageFile {
  if (!raw || typeof raw !== 'object') {
    return {
      id: '',
      tenant_id: '',
      application_code: '',
      original_file_name: '',
      content_type: 'application/octet-stream',
      size_bytes: 0,
      visibility: 'private',
      status: 'available',
      created_at: new Date(0).toISOString(),
    }
  }

  const r = stripInternalFileFields(raw as Record<string, unknown>)

  const metadata =
    r.metadata && typeof r.metadata === 'object' && !Array.isArray(r.metadata)
      ? Object.fromEntries(
          Object.entries(r.metadata as Record<string, unknown>).map(([k, v]) => [
            k,
            String(v),
          ])
        )
      : undefined

  return {
    id: asString(r.id),
    tenant_id: asString(r.tenant_id),
    application_code: asString(r.application_code),
    owner_user_id: asOptionalString(r.owner_user_id ?? r.uploaded_by) ?? null,
    created_by_user_id:
      asOptionalString(r.created_by_user_id ?? r.uploaded_by) ?? null,
    original_file_name: asString(
      r.original_file_name ?? r.original_name ?? r.name
    ),
    safe_file_name: asOptionalString(r.safe_file_name ?? r.name),
    content_type: asString(
      r.content_type ?? r.mime_type,
      'application/octet-stream'
    ),
    extension: asOptionalString(r.extension),
    size_bytes: asNumber(r.size_bytes ?? r.size),
    visibility: mapVisibility(r),
    category: asOptionalString(r.category) ?? null,
    entity_type: asOptionalString(r.entity_type) ?? null,
    entity_id: asOptionalString(r.entity_id) ?? null,
    status: mapStatus(r),
    metadata,
    created_at: asString(r.created_at, new Date().toISOString()),
    updated_at: asOptionalString(r.updated_at),
    deleted_at: asOptionalString(r.deleted_at) ?? null,
    download_url: asOptionalString(r.download_url ?? r.url),
    checksum: asOptionalString(r.checksum ?? r.hash),
  }
}

/**
 * Sanitise list/detail payloads that may be arrays or single objects.
 */
export function sanitiseFilePayload(data: unknown): unknown {
  if (Array.isArray(data)) {
    return data.map((item) =>
      item && typeof item === 'object'
        ? normalizeStorageFile(item)
        : item
    )
  }
  if (data && typeof data === 'object') {
    const obj = data as Record<string, unknown>
    // Paginated: { data: File[], total, page, ... }
    if (Array.isArray(obj.data)) {
      return {
        ...obj,
        data: obj.data.map((item) =>
          item && typeof item === 'object' ? normalizeStorageFile(item) : item
        ),
      }
    }
    // Single file (has id)
    if ('id' in obj && ('mime_type' in obj || 'content_type' in obj || 'original_name' in obj || 'original_file_name' in obj || 'size' in obj || 'size_bytes' in obj)) {
      return normalizeStorageFile(obj)
    }
  }
  return data
}
