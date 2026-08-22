/**
 * Exercises shipped tenant store + query key helpers for cross-tenant safety.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { QueryClient } from '@tanstack/react-query'
import { setQueryClient, getQueryClient } from '@/lib/query-client'
import { QUERY_KEYS } from '@/config/constants'
import { config } from '@/config'
import { useTenantStore } from '@/stores/tenant.store'

describe('tenant switch cache + query keys (shipped)', () => {
  beforeEach(() => {
    // Reset active tenant without relying on prior test state
    useTenantStore.setState({
      activeTenantId: null,
      activeTenantName: null,
      tenants: [],
    })
  })

  it('QUERY_KEYS.list includes tenant_id and application_code in key', () => {
    const filters = {
      tenant_id: 'tenant-A',
      application_code: config.app.code,
      page: 1,
    }
    const key = QUERY_KEYS.storage.files.list(filters)
    expect(key[0]).toBe('storage')
    expect(key).toEqual(['storage', 'files', 'list', filters])
    // Same logical list under different tenant must produce different keys
    const other = QUERY_KEYS.storage.files.list({
      ...filters,
      tenant_id: 'tenant-B',
    })
    expect(other).not.toEqual(key)
  })

  it('setActiveTenant removes storage query cache via getQueryClient', () => {
    const qc = new QueryClient()
    setQueryClient(qc)
    expect(getQueryClient()).toBe(qc)

    // Seed a tenant-A files query
    const tenantAKey = QUERY_KEYS.storage.files.list({
      tenant_id: 'tenant-A',
      application_code: 'storage-admin',
    })
    qc.setQueryData(tenantAKey, {
      data: [{ id: 'file-from-A' }],
      meta: { page: 1, page_size: 1, total: 1, total_pages: 1 },
      success: true,
    })
    expect(qc.getQueryData(tenantAKey)).toBeTruthy()

    const removeSpy = vi.spyOn(qc, 'removeQueries')

    useTenantStore.getState().setActiveTenant('tenant-B', 'Tenant B')

    expect(useTenantStore.getState().activeTenantId).toBe('tenant-B')
    expect(removeSpy).toHaveBeenCalled()
    const call = removeSpy.mock.calls[0]?.[0] as { queryKey?: unknown[] }
    expect(call?.queryKey).toEqual(['storage'])

    // Cache entry under storage should be gone after removeQueries(['storage'])
    expect(qc.getQueryData(tenantAKey)).toBeUndefined()
  })
})
