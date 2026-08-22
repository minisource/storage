'use client'

import { useTenantStore } from '@/stores/tenant.store'

export function useTenant() {
  const { activeTenantId, activeTenantName, tenants, setActiveTenant, setTenants, clearTenant } = useTenantStore()
  const hasTenant = activeTenantId !== null
  return { activeTenantId, activeTenantName, tenants, hasTenant, setActiveTenant, setTenants, clearTenant }
}
