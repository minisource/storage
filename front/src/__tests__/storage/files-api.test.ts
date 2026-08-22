/**
 * Exercises shipped filesApi against the real apiClient interceptors + paths.
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import MockAdapter from 'axios-mock-adapter'
import { apiClient, setTokenGetter, setTenantIdGetter } from '@/lib/api-client'
import { filesApi } from '@/api/services/files'
import { storagePath } from '@/config'

describe('filesApi (shipped)', () => {
  let mock: MockAdapter

  beforeEach(() => {
    mock = new MockAdapter(apiClient)
    setTokenGetter(() => 'tok')
    setTenantIdGetter(() => 't1')
  })

  afterEach(() => {
    mock.restore()
    setTokenGetter(() => null)
    setTenantIdGetter(() => null)
  })

  it('upload sends multipart FormData and Idempotency-Key', async () => {
    const base = storagePath('/files')
    let sawFormData = false
    let idempotency: string | undefined

    mock.onPost(base).reply((config) => {
      sawFormData = typeof FormData !== 'undefined' && config.data instanceof FormData
      const h = config.headers ?? {}
      if (typeof (h as { get?: (k: string) => unknown }).get === 'function') {
        idempotency = String(
          (h as { get: (k: string) => unknown }).get('Idempotency-Key') ?? ''
        )
      } else {
        const rec = h as Record<string, unknown>
        const key = Object.keys(rec).find(
          (k) => k.toLowerCase() === 'idempotency-key'
        )
        idempotency = key != null ? String(rec[key] ?? '') : ''
      }
      return [
        200,
        {
          success: true,
          result: {
            id: 'file-1',
            tenant_id: 't1',
            application_code: 'storage-admin',
            original_name: 'doc.pdf',
            mime_type: 'application/pdf',
            size: 12,
            visibility: 'private',
            status: 'available',
            created_at: '2026-01-01T00:00:00Z',
            storage_key: 'MUST_NOT_LEAK',
          },
        },
      ]
    })

    const file = new File(['hello'], 'doc.pdf', { type: 'application/pdf' })
    const result = await filesApi.upload(
      { file, visibility: 'private', category: 'document' },
      undefined,
      { idempotencyKey: 'upload-idem-42' }
    )

    expect(sawFormData).toBe(true)
    expect(idempotency).toBe('upload-idem-42')
    expect(result.id).toBe('file-1')
    expect(result.original_file_name).toBe('doc.pdf')
    expect(result.content_type).toBe('application/pdf')
    expect(result.size_bytes).toBe(12)
    expect(
      (result as unknown as Record<string, unknown>).storage_key
    ).toBeUndefined()
  })

  it('downloadFile requests blob responseType', async () => {
    const base = storagePath('/files')
    let responseType: string | undefined

    mock.onGet(`${base}/file-99/download`).reply((config) => {
      responseType = config.responseType
      const blob = new Blob(['binary-bytes'], { type: 'application/octet-stream' })
      return [200, blob, { 'content-type': 'application/octet-stream' }]
    })

    const blob = await filesApi.downloadFile('file-99')
    expect(responseType).toBe('blob')
    // jsdom/axios-mock may surface blob as Blob or ArrayBuffer-like binary body
    expect(blob).toBeTruthy()
    const size =
      typeof (blob as Blob).size === 'number'
        ? (blob as Blob).size
        : (blob as unknown as ArrayBuffer).byteLength
    expect(size).toBeGreaterThan(0)
  })

  it('downloadFileWithMeta reads Content-Disposition filename', async () => {
    const base = storagePath('/files')
    mock.onGet(`${base}/file-meta/download`).reply(() => {
      const blob = new Blob(['x'], { type: 'image/png' })
      return [
        200,
        blob,
        {
          'content-type': 'image/png',
          'content-disposition': 'attachment; filename="photo.png"',
        },
      ]
    })

    const meta = await filesApi.downloadFileWithMeta('file-meta')
    expect(meta.blob).toBeInstanceOf(Blob)
    expect(meta.filename).toBe('photo.png')
    expect(meta.contentType).toContain('image/png')
  })

  it('listFiles normalises backend paginated payload', async () => {
    const base = storagePath('/files')
    mock.onGet(base).reply(200, {
      success: true,
      result: {
        data: [
          {
            id: 'a',
            tenant_id: 't1',
            application_code: 'app',
            original_name: 'a.txt',
            mime_type: 'text/plain',
            size: 1,
            visibility: 'private',
            status: 'available',
            created_at: '2026-01-01T00:00:00Z',
          },
        ],
        total: 1,
        page: 1,
        page_size: 25,
        total_pages: 1,
      },
    })

    const list = await filesApi.listFiles({ page: 1, page_size: 25 })
    expect(list.data).toHaveLength(1)
    expect(list.data[0].original_file_name).toBe('a.txt')
    expect(list.meta.total).toBe(1)
  })
})
