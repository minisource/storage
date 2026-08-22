'use client'

import { useQuery } from '@tanstack/react-query'
import { settingsApi } from '@/api/services/settings'
import { useTenantStore } from '@/stores/tenant.store'
import type { StorageUsageResponse } from '@/types/storage'

/**
 * TanStack Query hook for fetching storage usage statistics.
 *
 * Only fires when an active tenant is selected. Data is considered
 * fresh for 1 minute (`staleTime: 60_000`) to avoid excessive refetches
 * on dashboard navigation.
 *
 * @returns Standard TanStack Query result with `StorageUsageResponse` data.
 */
export function useStorageUsage() {
  const { activeTenantId } = useTenantStore()

  return useQuery<StorageUsageResponse>({
    queryKey: ['storage', 'usage', activeTenantId],
    queryFn: () => settingsApi.getUsage(),
    enabled: !!activeTenantId,
    staleTime: 60_000,
  })
}
