import type { FileFilter } from '@/types/storage'

/**
 * TanStack Query cache keys for storage resources.
 * All tenant-scoped keys are nested under ['storage'] so that
 * a single invalidateQueries({ queryKey: QUERY_KEYS.storage.all })
 * flushes every tenant-scoped entry on tenant switch.
 */
export const QUERY_KEYS = {
  storage: {
    all: ['storage'] as const,
    files: {
      all: ['storage', 'files'] as const,
      list: (params?: FileFilter) => ['storage', 'files', 'list', params] as const,
      detail: (id: string) => ['storage', 'files', id] as const,
      shares: (id: string) => ['storage', 'files', id, 'shares'] as const,
    },
    folders: {
      all: ['storage', 'folders'] as const,
      list: (params?: Record<string, unknown>) => ['storage', 'folders', 'list', params] as const,
    },
  },
} as const

export const CACHE_TIME = {
  short: 1000 * 60,        // 1 minute
  medium: 1000 * 60 * 5,   // 5 minutes
  long: 1000 * 60 * 30,    // 30 minutes
} as const
