'use client'

import { useState, useCallback } from 'react'
import { useRouter } from 'next/navigation'
import { useQueryClient } from '@tanstack/react-query'
import { Plus } from 'lucide-react'
import Link from 'next/link'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { FileFilters } from '@/components/storage/file-filters'
import { FileListTable } from '@/components/storage/file-list-table'
import { DeleteConfirmDialog } from '@/components/storage/delete-confirm-dialog'
import { useFiles } from '@/hooks/use-files'
import { useFileDownload } from '@/hooks/use-file-download'
import { filesApi } from '@/api/services/files'
import { QUERY_KEYS } from '@/config/constants'
import { parseStorageError } from '@/lib/error-parser'
import type { FileFilter, StorageFile } from '@/types/storage'

export default function FilesPage() {
  const router = useRouter()
  const queryClient = useQueryClient()
  const { download } = useFileDownload()

  const [filters, setFilters] = useState<
    Omit<FileFilter, 'tenant_id' | 'page' | 'page_size'>
  >({})
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(25)
  const [fileToDelete, setFileToDelete] = useState<StorageFile | null>(null)
  const [isDeleting, setIsDeleting] = useState(false)

  const { data, isLoading, isError, error, refetch } = useFiles({
    ...filters,
    page,
    page_size: pageSize,
  })

  const handleFiltersChange = useCallback((newFilters: FileFilter) => {
    setFilters(newFilters)
    setPage(1)
  }, [])

  const handlePageSizeChange = useCallback((size: number) => {
    setPageSize(size)
    setPage(1)
  }, [])

  const handleDeleteCancel = useCallback(() => {
    if (!isDeleting) setFileToDelete(null)
  }, [isDeleting])

  const handleDeleteConfirm = useCallback(async () => {
    if (!fileToDelete) return
    setIsDeleting(true)
    try {
      await filesApi.deleteFile(fileToDelete.id)
      toast.success('File deleted')
      setFileToDelete(null)
      await queryClient.invalidateQueries({
        queryKey: QUERY_KEYS.storage.files.all,
      })
    } catch (err) {
      const parsed = parseStorageError(err)
      toast.error(parsed.message)
    } finally {
      setIsDeleting(false)
    }
  }, [fileToDelete, queryClient])

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Files</h1>
          <p className="text-muted-foreground">
            Manage uploaded files across tenants
          </p>
        </div>
        <Button asChild>
          <Link href="/files/upload">
            <Plus className="mr-2 h-4 w-4" />
            Upload
          </Link>
        </Button>
      </div>

      <FileFilters filters={filters} onChange={handleFiltersChange} />

      <FileListTable
        data={data}
        isLoading={isLoading}
        isError={isError}
        error={error}
        currentPage={page}
        pageSize={pageSize}
        onPageChange={setPage}
        onPageSizeChange={handlePageSizeChange}
        onView={(file) => router.push(`/files/${file.id}`)}
        onDownload={download}
        onDelete={(file) => setFileToDelete(file)}
        onRetry={() => void refetch()}
      />

      <DeleteConfirmDialog
        open={fileToDelete !== null}
        fileName={fileToDelete?.original_file_name ?? ''}
        onConfirm={() => void handleDeleteConfirm()}
        onCancel={handleDeleteCancel}
        isLoading={isDeleting}
      />
    </div>
  )
}
