import { api, apiClient } from '@/api/base'
import { storagePath } from '@/config'
import type { UploadSessionResponse } from '@/types/storage'

function base(): string {
  return storagePath('/uploads')
}

export const uploadsApi = {
  /** Create chunked upload session (backend: POST /uploads). */
  createUploadSession: (params: {
    filename: string
    content_type: string
    size_bytes: number
    tenant_id: string
    application_code?: string
  }): Promise<UploadSessionResponse> =>
    api.post<UploadSessionResponse>(base(), params),

  uploadChunk: (
    sessionId: string,
    chunk: Blob,
    chunkIndex: number,
    onProgress?: (percent: number) => void
  ): Promise<void> => {
    const formData = new FormData()
    formData.append('chunk', chunk)
    formData.append('chunk_index', String(chunkIndex))
    return apiClient
      .post(`${base()}/${sessionId}/chunks`, formData, {
        onUploadProgress: (e) => {
          if (onProgress && e.total) {
            onProgress(Math.round((e.loaded * 100) / e.total))
          }
        },
      })
      .then(() => undefined)
  },

  completeUpload: (sessionId: string): Promise<void> =>
    api.post<void>(`${base()}/${sessionId}/complete`),

  cancelUpload: (sessionId: string): Promise<void> =>
    api.delete<void>(`${base()}/${sessionId}`),
}
