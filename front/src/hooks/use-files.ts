'use client'

import { useQuery } from '@tanstack/react-query'
import { filesApi } from '@/api/services/files'
import { sharesApi } from '@/api/services/shares'
import { QUERY_KEYS } from '@/config/constants'
import { useTenantStore } from '@/stores/tenant.store'
import { config } from '@/config'
import type { FileFilter } from '@/types/storage'

export function useFiles(
  filters?: Omit<FileFilter, 'tenant_id'>
) {
  const { activeTenantId } = useTenantStore()

  // application_code may be overridden by admin filter; default from env
  const applicationCode = filters?.application_code || config.app.code

  const effectiveFilters: FileFilter = {
    ...filters,
    tenant_id: activeTenantId ?? undefined,
    application_code: applicationCode,
  }

  return useQuery({
    queryKey: QUERY_KEYS.storage.files.list(effectiveFilters),
    queryFn: () => filesApi.listFiles(effectiveFilters),
    enabled: !!activeTenantId,
  })
}

export function useFile(fileId: string) {
  const { activeTenantId } = useTenantStore()

  return useQuery({
    // Include tenant in key to avoid cross-tenant cache bleed
    queryKey: [...QUERY_KEYS.storage.files.detail(fileId), activeTenantId],
    queryFn: () => filesApi.getFile(fileId),
    enabled: !!fileId && !!activeTenantId,
  })
}

export function useFileShares(fileId: string) {
  const { activeTenantId } = useTenantStore()

  return useQuery({
    queryKey: [...QUERY_KEYS.storage.files.shares(fileId), activeTenantId],
    queryFn: () => sharesApi.listShares(fileId),
    enabled: !!fileId && !!activeTenantId,
  })
}
