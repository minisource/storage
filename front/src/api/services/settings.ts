import { api } from '@/api/base'
import { storagePath } from '@/config'
import type { StorageUsageResponse } from '@/types/storage'

function base(): string {
  return storagePath('/settings')
}

export const settingsApi = {
  /**
   * Fetch storage usage statistics for the current tenant.
   */
  getUsage: (): Promise<StorageUsageResponse> =>
    api.get<StorageUsageResponse>(`${base()}/usage`),

  /**
   * List all settings entries (admin only).
   */
  listSettings: (): Promise<Record<string, unknown>[]> =>
    api.get<Record<string, unknown>[]>(base()),
}
