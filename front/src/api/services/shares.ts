import { api } from '@/api/base'
import { storagePath } from '@/config'
import type { ShareResponse, CreateShareRequest } from '@/types/storage'

function sharesBase(): string {
  return storagePath('/shares')
}

function filesBase(): string {
  return storagePath('/files')
}

export const sharesApi = {
  createShare: (input: CreateShareRequest): Promise<ShareResponse> =>
    api.post<ShareResponse>(sharesBase(), input),

  /** List shares for a file (backend: GET /files/:file_id/shares). */
  listShares: (fileId: string): Promise<ShareResponse[]> =>
    api.get<ShareResponse[]>(`${filesBase()}/${fileId}/shares`),

  deleteShare: (shareId: string): Promise<void> =>
    api.delete<void>(`${sharesBase()}/${shareId}`),
}
