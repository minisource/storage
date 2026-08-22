import { api } from '@/api/base'
import { storagePath } from '@/config'
import type { FolderResponse } from '@/types/storage'

function base(): string {
  return storagePath('/folders')
}

export const foldersApi = {
  createFolder: (
    tenantId: string,
    name: string,
    parentId?: string
  ): Promise<FolderResponse> =>
    api.post<FolderResponse>(base(), {
      tenant_id: tenantId,
      name,
      parent_id: parentId,
    }),

  listFolders: (params?: Record<string, unknown>): Promise<FolderResponse[]> =>
    api.get<FolderResponse[]>(base(), params),

  getFolder: (folderId: string): Promise<FolderResponse> =>
    api.get<FolderResponse>(`${base()}/${folderId}`),

  deleteFolder: (folderId: string): Promise<void> =>
    api.delete<void>(`${base()}/${folderId}`),
}
