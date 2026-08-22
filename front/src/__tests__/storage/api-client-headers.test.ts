/**
 * Exercises the shipped Axios interceptors in src/lib/api-client.ts.
 * Captures request headers from real interceptor chain via axios-mock-adapter.
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import MockAdapter from 'axios-mock-adapter'
import {
  apiClient,
  setTokenGetter,
  setTenantIdGetter,
  setLanguageGetter,
} from '@/lib/api-client'
import { config } from '@/config'

describe('api-client request interceptors (shipped)', () => {
  let mock: MockAdapter
  let lastHeaders: Record<string, string>

  beforeEach(() => {
    mock = new MockAdapter(apiClient)
    lastHeaders = {}
    setTokenGetter(() => 'test-access-token')
    setTenantIdGetter(() => 'tenant-abc-123')
    setLanguageGetter(() => 'fa')

    mock.onAny().reply((config) => {
      const h = config.headers ?? {}
      // AxiosHeaders or plain object
      const get = (name: string): string => {
        if (typeof (h as { get?: (k: string) => unknown }).get === 'function') {
          return String((h as { get: (k: string) => unknown }).get(name) ?? '')
        }
        const rec = h as Record<string, unknown>
        const key = Object.keys(rec).find(
          (k) => k.toLowerCase() === name.toLowerCase()
        )
        return key != null ? String(rec[key] ?? '') : ''
      }
      lastHeaders = {
        Authorization: get('Authorization'),
        'X-Tenant-Id': get('X-Tenant-Id'),
        'X-Application-Code': get('X-Application-Code'),
        'X-Language': get('X-Language'),
        'Accept-Language': get('Accept-Language'),
        'X-Request-Id': get('X-Request-Id'),
        'X-Correlation-Id': get('X-Correlation-Id'),
        'Idempotency-Key': get('Idempotency-Key'),
      }
      return [200, { success: true, result: { ok: true } }]
    })
  })

  afterEach(() => {
    mock.restore()
    setTokenGetter(() => null)
    setTenantIdGetter(() => null)
    setLanguageGetter(() => 'fa')
  })

  it('attaches Authorization Bearer token', async () => {
    await apiClient.get('/v1/storage/files')
    expect(lastHeaders.Authorization).toBe('Bearer test-access-token')
  })

  it('attaches X-Tenant-Id', async () => {
    await apiClient.get('/v1/storage/files')
    expect(lastHeaders['X-Tenant-Id']).toBe('tenant-abc-123')
  })

  it('attaches X-Application-Code from config', async () => {
    await apiClient.get('/v1/storage/files')
    expect(lastHeaders['X-Application-Code']).toBe(config.app.code)
    expect(lastHeaders['X-Application-Code'].length).toBeGreaterThan(0)
  })

  it('attaches X-Language and Accept-Language for fa', async () => {
    await apiClient.get('/v1/storage/files')
    expect(lastHeaders['X-Language']).toBe('fa')
    expect(lastHeaders['Accept-Language']).toContain('fa')
  })

  it('attaches X-Request-Id and X-Correlation-Id UUIDs', async () => {
    await apiClient.get('/v1/storage/files')
    const uuidish =
      /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
    expect(lastHeaders['X-Request-Id']).toMatch(uuidish)
    expect(lastHeaders['X-Correlation-Id']).toMatch(uuidish)
  })

  it('auto-attaches Idempotency-Key on POST mutation', async () => {
    await apiClient.post('/v1/storage/files', { name: 'x' })
    const uuidish =
      /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
    expect(lastHeaders['Idempotency-Key']).toMatch(uuidish)
  })

  it('preserves caller-provided Idempotency-Key on upload mutation', async () => {
    await apiClient.post('/v1/storage/files', new FormData(), {
      headers: { 'Idempotency-Key': 'stable-idem-key-001' },
    })
    expect(lastHeaders['Idempotency-Key']).toBe('stable-idem-key-001')
  })

  it('does not attach Authorization when token getter returns null', async () => {
    setTokenGetter(() => null)
    await apiClient.get('/v1/storage/files')
    expect(lastHeaders.Authorization).toBe('')
  })
})
