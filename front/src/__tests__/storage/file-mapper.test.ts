import { describe, it, expect } from 'vitest'
import {
  normalizeStorageFile,
  stripInternalFileFields,
  sanitiseFilePayload,
} from '@/lib/file-mapper'

describe('stripInternalFileFields', () => {
  it('removes storage_key, path, object_key, storage_provider, internal_path', () => {
    const raw = {
      id: '1',
      storage_key: 'secret/key',
      path: 'tenant/file.bin',
      object_key: 'obj',
      storage_provider: 'local',
      internal_path: '/var/data',
      original_name: 'a.png',
    }
    const safe = stripInternalFileFields(raw)
    expect(safe).not.toHaveProperty('storage_key')
    expect(safe).not.toHaveProperty('path')
    expect(safe).not.toHaveProperty('object_key')
    expect(safe).not.toHaveProperty('storage_provider')
    expect(safe).not.toHaveProperty('internal_path')
    expect(safe.id).toBe('1')
  })
})

describe('normalizeStorageFile', () => {
  it('maps backend FileResponse fields to StorageFile DTO', () => {
    const file = normalizeStorageFile({
      id: 'abc',
      tenant_id: 't1',
      application_code: 'storage-admin',
      original_name: 'photo.JPG',
      mime_type: 'image/jpeg',
      size: 1024,
      visibility: 'private',
      status: 'available',
      storage_key: 'MUST_NOT_LEAK',
      path: 'MUST_NOT_LEAK',
      storage_provider: 'local',
      url: 'https://example.com/dl',
      uploaded_by: 'user-1',
      created_at: '2026-01-01T00:00:00Z',
    })

    expect(file.id).toBe('abc')
    expect(file.original_file_name).toBe('photo.JPG')
    expect(file.content_type).toBe('image/jpeg')
    expect(file.size_bytes).toBe(1024)
    expect(file.download_url).toBe('https://example.com/dl')
    expect(file.owner_user_id).toBe('user-1')
    expect(file).not.toHaveProperty('storage_key')
    expect((file as unknown as Record<string, unknown>).storage_key).toBeUndefined()
    expect((file as unknown as Record<string, unknown>).path).toBeUndefined()
  })

  it('defaults visibility from is_public', () => {
    const file = normalizeStorageFile({
      id: 'x',
      tenant_id: 't',
      application_code: 'a',
      name: 'f.txt',
      mime_type: 'text/plain',
      size: 1,
      is_public: true,
      created_at: '2026-01-01T00:00:00Z',
    })
    expect(file.visibility).toBe('public')
  })
})

describe('sanitiseFilePayload', () => {
  it('normalises paginated list data', () => {
    const payload = sanitiseFilePayload({
      data: [
        {
          id: '1',
          tenant_id: 't',
          application_code: 'a',
          original_name: 'a.png',
          mime_type: 'image/png',
          size: 10,
          storage_key: 'x',
          created_at: '2026-01-01T00:00:00Z',
        },
      ],
      total: 1,
      page: 1,
      page_size: 20,
      total_pages: 1,
    }) as { data: Array<{ original_file_name: string; size_bytes: number }> }

    expect(payload.data[0].original_file_name).toBe('a.png')
    expect(payload.data[0].size_bytes).toBe(10)
    expect((payload.data[0] as Record<string, unknown>).storage_key).toBeUndefined()
  })
})
