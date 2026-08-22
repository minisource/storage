'use client'

import { use } from 'react'
import { useRouter } from 'next/navigation'
import { ArrowLeft } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { FileDetails } from '@/components/storage/file-details'
import { ShareLinkForm } from '@/components/storage/share-link-form'
import { useFile } from '@/hooks/use-files'
import { parseStorageError } from '@/lib/error-parser'
import { useQueryClient } from '@tanstack/react-query'
import { QUERY_KEYS } from '@/config/constants'

interface FileDetailPageProps {
  params: Promise<{ id: string }>
}

export default function FileDetailPage({ params }: FileDetailPageProps) {
  const { id } = use(params)
  const router = useRouter()
  const queryClient = useQueryClient()
  const { data: file, isLoading, isError, error, refetch } = useFile(id)

  const invalidate = async () => {
    await queryClient.invalidateQueries({
      queryKey: QUERY_KEYS.storage.files.all,
    })
    await refetch()
  }

  return (
    <div className="mx-auto max-w-3xl space-y-6">
      <div className="flex items-center gap-4">
        <Button
          variant="ghost"
          size="icon"
          onClick={() => router.push('/files')}
          aria-label="Back to files"
        >
          <ArrowLeft className="h-4 w-4" />
        </Button>
        <div>
          <h1 className="text-2xl font-bold tracking-tight">File Details</h1>
          <p className="text-muted-foreground font-mono text-sm">{id}</p>
        </div>
      </div>

      {isLoading && (
        <div className="space-y-3">
          <Skeleton className="h-40 w-full" />
          <Skeleton className="h-64 w-full" />
        </div>
      )}

      {isError && (
        <div className="rounded-lg border border-destructive/50 p-6 text-center">
          <p className="text-destructive">{parseStorageError(error).message}</p>
          <Button variant="outline" className="mt-3" onClick={() => void refetch()}>
            Retry
          </Button>
        </div>
      )}

      {file && (
        <>
          <FileDetails
            file={file}
            onDelete={async () => {
              await invalidate()
              router.push('/files')
            }}
            // Restore only when backend supports it — hide by not passing when unavailable
            // onRestore is optional; leave undefined so UI does not offer restore unless wired
          />
          {file.status !== 'deleted' && file.status !== 'quarantined' && (
            <div className="rounded-lg border p-4">
              <h3 className="mb-3 text-base font-semibold">Share link</h3>
              <ShareLinkForm fileId={file.id} />
            </div>
          )}
        </>
      )}
    </div>
  )
}
