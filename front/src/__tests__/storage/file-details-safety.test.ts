/**
 * Ensures safe DTO used by details UI never carries internal path fields.
 * Drives normalizeStorageFile (same path FileDetails consumes via useFile).
 */
import { describe, expect, it } from 'vitest'
import { normalizeStorageFile } from '@/lib/file-mapper'
import type { StorageFile } from '@/types/storage'

const INTERNAL = [
  'storage_key',
  'storage_provider',
  'internal_path',
  'object_key',
  'path',
] as const

function assertNoInternalFields(file: StorageFile) {
  const rec = file as unknown as Record<string, unknown>
  for (const key of INTERNAL) {
    expect(rec).not.toHaveProperty(key)
    expect(rec[key]).toBeUndefined()
  }
}

describe('file details safe metadata (shipped mapper)', () => {
  it('strips internal fields that must never render in FileDetails', () => {
    const file = normalizeStorageFile({
      id: 'f1',
      tenant_id: 't1',
      application_code: 'storage-admin',
      original_name: 'secret.pdf',
      mime_type: 'application/pdf',
      size: 100,
      visibility: 'private',
      status: 'available',
      created_at: '2026-01-01T00:00:00Z',
      storage_key: 'tenants/t1/obj',
      storage_provider: 'local',
      internal_path: '/var/data/x',
      object_key: 'obj-key',
      path: 'relative/path',
      hash: 'abc',
    })

    assertNoInternalFields(file)
    expect(file.id).toBe('f1')
    expect(file.original_file_name).toBe('secret.pdf')
    expect(file.checksum).toBe('abc')
  })

  it('never requires object_key for a valid StorageFile DTO', () => {
    const file = normalizeStorageFile({
      id: 'f2',
      tenant_id: 't1',
      application_code: 'app',
      original_file_name: 'a.png',
      content_type: 'image/png',
      size_bytes: 10,
      visibility: 'public',
      status: 'available',
      created_at: '2026-01-01T00:00:00Z',
    })
    expect(file.visibility).toBe('public')
    assertNoInternalFields(file)
  })
})
