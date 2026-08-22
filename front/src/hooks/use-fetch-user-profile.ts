'use client'

import { useEffect } from 'react'
import { useAuthStore } from '@/stores/auth.store'
import { useTenantStore } from '@/stores/tenant.store'
import { authApi } from '@/api/services/auth'

/**
 * Fetches the authenticated user's profile and tenant list after login.
 *
 * When `isAuthenticated` becomes true and the user object is still null,
 * the hook calls `authApi.getUserInfo()` and hydrates both the auth store
 * (user profile) and the tenant store (tenant list + auto-select first tenant).
 *
 * Should be mounted once near the app root (e.g. in a layout or provider).
 */
export function useFetchUserProfile() {
  const { isAuthenticated, user, setUser } = useAuthStore()
  const { activeTenantId, tenants, setTenants, setActiveTenant } = useTenantStore()

  useEffect(() => {
    if (!isAuthenticated) return
    // Skip if we already have both user and tenants
    if (user !== null && tenants.length > 0) return

    let cancelled = false

    async function fetchProfile() {
      try {
        const profile = await authApi.getUserInfo()

        if (cancelled) return

        if (!user) {
          setUser(profile)
        }

        const nextTenants = profile.tenants ?? []
        if (nextTenants.length > 0) {
          setTenants(nextTenants)
        }

        // Auto-select the first tenant if none is active
        if (!activeTenantId && nextTenants.length > 0) {
          setActiveTenant(nextTenants[0].id, nextTenants[0].name)
        }
      } catch {
        // Avoid logging tokens; silent fail — 401 handler redirects if needed
      }
    }

    void fetchProfile()

    return () => {
      cancelled = true
    }
  }, [
    isAuthenticated,
    user,
    tenants.length,
    setUser,
    setTenants,
    activeTenantId,
    setActiveTenant,
  ])
}
