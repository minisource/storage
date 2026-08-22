import { api, apiClient } from '@/api/base'
import { storagePath } from '@/config'
import { normalizeStorageFile } from '@/lib/file-mapper'
import type {
  StorageFile,
  FileFilter,
  FileListResponse,
  UploadFileRequest,
  CreateSignedUrlInput,
  SignedUrlResponse,
  RequestOptions,
} from '@/types/storage'
import { v4 as uuidv4 } from 'uuid'

function filesBase(): string {
  return storagePath('/files')
}

function toQueryParams(filters?: FileFilter): Record<string, unknown> {
  if (!filters) return {}
  const params: Record<string, unknown> = {}

  if (filters.application_code) params.application_code = filters.application_code
  if (filters.category) params.category = filters.category
  if (filters.entity_type) params.entity_type = filters.entity_type
  if (filters.entity_id) params.entity_id = filters.entity_id
  if (filters.visibility) params.visibility = filters.visibility
  if (filters.status) params.status = filters.status
  if (filters.mime_type || filters.content_type) {
    params.mime_type = filters.mime_type || filters.content_type
  }
  if (filters.from_date || filters.from) params.from_date = filters.from_date || filters.from
  if (filters.to_date || filters.to) params.to_date = filters.to_date || filters.to
  if (filters.page != null) params.page = filters.page
  if (filters.page_size != null || filters.limit != null) {
    params.page_size = filters.page_size ?? filters.limit
  }
  if (filters.sort_by) params.sort_by = filters.sort_by
  if (filters.sort_order) params.sort_order = filters.sort_order
  if (filters.folder_id) params.folder_id = filters.folder_id
  if (filters.owner_user_id) params.owner_user_id = filters.owner_user_id
  // Backend filters by name; frontend uses search
  if (filters.search) params.name = filters.search

  return params
}

function normalizeListPayload(raw: unknown): FileListResponse {
  if (!raw || typeof raw !== 'object') {
    return {
      data: [],
      meta: { page: 1, page_size: 0, total: 0, total_pages: 0 },
      success: true,
    }
  }

  const r = raw as Record<string, unknown>
  // Already FileListResponse-shaped
  if (Array.isArray(r.data) && r.meta && typeof r.meta === 'object') {
    const meta = r.meta as Record<string, number>
    return {
      data: (r.data as unknown[]).map(normalizeStorageFile),
      meta: {
        page: meta.page ?? 1,
        page_size: meta.page_size ?? 20,
        total: meta.total ?? 0,
        total_pages: meta.total_pages ?? 0,
      },
      success: true,
    }
  }

  // Backend PaginatedResponse: { data, total, page, page_size, total_pages }
  if (Array.isArray(r.data)) {
    return {
      data: (r.data as unknown[]).map(normalizeStorageFile),
      meta: {
        page: Number(r.page ?? 1),
        page_size: Number(r.page_size ?? 20),
        total: Number(r.total ?? 0),
        total_pages: Number(r.total_pages ?? 0),
      },
      success: true,
    }
  }

  // Bare array
  if (Array.isArray(raw)) {
    const data = (raw as unknown[]).map(normalizeStorageFile)
    return {
      data,
      meta: {
        page: 1,
        page_size: data.length,
        total: data.length,
        total_pages: 1,
      },
      success: true,
    }
  }

  return {
    data: [],
    meta: { page: 1, page_size: 0, total: 0, total_pages: 0 },
    success: true,
  }
}

export const filesApi = {
  /**
   * Upload a file using multipart/form-data.
   * Sends Idempotency-Key (auto or provided).
   */
  upload: async (
    input: UploadFileRequest,
    onUploadProgress?: (percent: number) => void,
    options?: RequestOptions
  ): Promise<StorageFile> => {
    const formData = new FormData()
    formData.append('file', input.file)
    if (input.category) formData.append('category', input.category)
    if (input.entity_type) formData.append('entity_type', input.entity_type)
    if (input.entity_id) formData.append('entity_id', input.entity_id)
    if (input.visibility) formData.append('visibility', input.visibility)
    if (input.folder_id) formData.append('folder_id', input.folder_id)
    if (input.metadata) {
      formData.append('metadata', JSON.stringify(input.metadata))
    }

    const response = await apiClient.post(filesBase(), formData, {
      headers: {
        'Idempotency-Key': options?.idempotencyKey ?? uuidv4(),
      },
      signal: options?.signal,
      onUploadProgress: (progressEvent) => {
        if (onUploadProgress && progressEvent.total) {
          const percent = Math.round(
            (progressEvent.loaded * 100) / progressEvent.total
          )
          onUploadProgress(percent)
        }
      },
    })

    const body = response.data
    const payload =
      body?.result ?? body?.data ?? body
    return normalizeStorageFile(payload)
  },

  /** Get file metadata by ID. */
  getFile: async (fileId: string): Promise<StorageFile> => {
    const raw = await api.get<unknown>(`${filesBase()}/${fileId}`)
    return normalizeStorageFile(raw)
  },

  /** List/search files with filters + pagination. */
  listFiles: async (filters?: FileFilter): Promise<FileListResponse> => {
    const raw = await api.get<unknown>(filesBase(), toQueryParams(filters))
    return normalizeListPayload(raw)
  },

  /**
   * Download a file as a Blob.
   * MUST use responseType: 'blob'.
   */
  downloadFile: async (fileId: string): Promise<Blob> => {
    const res = await apiClient.get(`${filesBase()}/${fileId}/download`, {
      responseType: 'blob',
    })
    // If server returned JSON error as blob, surface a clear error
    const contentType = String(res.headers['content-type'] ?? '')
    if (contentType.includes('application/json')) {
      const text = await (res.data as Blob).text()
      try {
        const parsed = JSON.parse(text) as { message?: string; error?: string }
        throw {
          message: parsed.message || parsed.error || 'Download failed',
          code: 'storage_download_failed',
          status: res.status,
        }
      } catch (e) {
        if (e && typeof e === 'object' && 'code' in e) throw e
        throw {
          message: 'Download failed',
          code: 'storage_download_failed',
          status: res.status,
        }
      }
    }
    return res.data as Blob
  },

  /**
   * Download with Content-Disposition filename when available.
   */
  downloadFileWithMeta: async (
    fileId: string
  ): Promise<{ blob: Blob; filename?: string; contentType?: string }> => {
    const res = await apiClient.get(`${filesBase()}/${fileId}/download`, {
      responseType: 'blob',
    })
    const contentType = String(res.headers['content-type'] ?? '')
    if (contentType.includes('application/json')) {
      const text = await (res.data as Blob).text()
      let message = 'Download failed'
      try {
        const parsed = JSON.parse(text) as { message?: string; error?: string }
        message = parsed.message || parsed.error || message
      } catch {
        // ignore
      }
      throw { message, code: 'storage_download_failed', status: res.status }
    }

    const disposition = String(res.headers['content-disposition'] || '')
    let filename: string | undefined
    const match =
      /filename\*=UTF-8''([^;]+)|filename="([^"]+)"|filename=([^;]+)/i.exec(
        disposition
      )
    if (match) {
      filename = decodeURIComponent(
        (match[1] || match[2] || match[3] || '').trim()
      )
    }

    return {
      blob: res.data as Blob,
      filename,
      contentType: contentType || undefined,
    }
  },

  /** Soft-delete a file by ID. */
  deleteFile: (fileId: string, options?: RequestOptions): Promise<void> =>
    api.delete<void>(`${filesBase()}/${fileId}`, {
      headers: options?.idempotencyKey
        ? { 'Idempotency-Key': options.idempotencyKey }
        : undefined,
      signal: options?.signal,
    }),

  /** Update file metadata. */
  updateFile: (
    fileId: string,
    updates: Partial<
      Pick<
        StorageFile,
        'visibility' | 'category' | 'entity_type' | 'entity_id' | 'metadata'
      >
    >
  ): Promise<StorageFile> =>
    api
      .patch<unknown>(`${filesBase()}/${fileId}`, updates)
      .then(normalizeStorageFile),

  /**
   * Restore a soft-deleted file.
   * Backend may not implement this; callers should handle 404.
   */
  restoreFile: (fileId: string): Promise<StorageFile> =>
    api
      .post<unknown>(`${filesBase()}/${fileId}/restore`)
      .then(normalizeStorageFile),

  /**
   * Create a temporary download URL (backend: GET /files/:id/url).
   */
  createSignedUrl: async (
    fileId: string,
    input?: CreateSignedUrlInput
  ): Promise<SignedUrlResponse> => {
    const raw = await api.get<unknown>(`${filesBase()}/${fileId}/url`, {
      expires: input?.expires_seconds ?? 3600,
    })
    const r = (raw ?? {}) as Record<string, unknown>
    return {
      url: String(r.url ?? ''),
      expires: Number(r.expires ?? input?.expires_seconds ?? 3600),
    }
  },
}
