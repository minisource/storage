import { create } from 'zustand'
import { persist, createJSONStorage } from 'zustand/middleware'
import type { TenantSummary } from '@/types/common'
import { getQueryClient } from '@/lib/query-client'

/**
 * Tenant store.
 * Manages the active tenant and list of available tenants.
 * On tenant switch, invalidates all storage-scoped React Query cache entries
 * to prevent stale cross-tenant data display.
 *
 * @validates Requirements 5.2, 5.3, 14.4
 */

interface TenantState {
  activeTenantId: string | null
  activeTenantName: string | null
  tenants: TenantSummary[]
  setActiveTenant: (id: string, name: string) => void
  setTenants: (tenants: TenantSummary[]) => void
  clearTenant: () => void
}

export const useTenantStore = create<TenantState>()(
  persist(
    (set) => ({
      activeTenantId: null,
      activeTenantName: null,
      tenants: [],

      setActiveTenant: (id: string, name: string) => {
        set({ activeTenantId: id, activeTenantName: name })

        // Drop tenant-scoped cache so Tenant A data never shows under Tenant B
        const queryClient = getQueryClient()
        if (queryClient) {
          // removeQueries is stronger than invalidate — prevents brief stale flash
          queryClient.removeQueries({ queryKey: ['storage'] })
        }
      },

      setTenants: (tenants: TenantSummary[]) => {
        set({ tenants })
      },

      clearTenant: () => {
        set({
          activeTenantId: null,
          activeTenantName: null,
          tenants: [],
        })
      },
    }),
    {
      name: 'tenant-storage',
      storage: createJSONStorage(() => {
        if (typeof window === 'undefined') return localStorage
        return window.localStorage
      }),
      partialize: (state) => ({
        activeTenantId: state.activeTenantId,
        activeTenantName: state.activeTenantName,
        tenants: state.tenants,
      }),
    }
  )
)
