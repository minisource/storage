'use client'

import { filesApi } from '@/api/services/files'
import { parseStorageError } from '@/lib/error-parser'
import { toast } from 'sonner'
import type { StorageFile } from '@/types/storage'

/**
 * Returns a download function that:
 * 1. Guards against deleted/quarantined files
 * 2. Fetches the file as a Blob
 * 3. Reads filename from Content-Disposition (or falls back to original_file_name)
 * 4. Triggers a browser file save
 */
export function useFileDownload() {
  const download = async (file: StorageFile) => {
    if (file.status === 'deleted' || file.status === 'quarantined') {
      toast.error(
        file.status === 'deleted'
          ? 'This file has been deleted'
          : 'This file is quarantined and cannot be downloaded'
      )
      return
    }

    try {
      const { blob, filename } = await filesApi.downloadFileWithMeta(file.id)
      const safeName = filename || file.original_file_name || `file-${file.id}`

      const url = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = safeName
      document.body.appendChild(anchor)
      anchor.click()
      document.body.removeChild(anchor)
      setTimeout(() => URL.revokeObjectURL(url), 100)
    } catch (error) {
      const parsed = parseStorageError(error)
      toast.error(parsed.message)
    }
  }

  return { download }
}
