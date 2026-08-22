'use client'

/**
 * File details view.
 *
 * Displays all safe metadata fields for a StorageFile and provides action
 * buttons (download, copy ID, delete, restore).
 *
 * Security invariants:
 *  - MUST NOT render storage_key, internal_path, or storage_provider.
 *  - Download AND preview are both disabled together when
 *    status === 'deleted' || status === 'quarantined'.
 *    The single `isAccessible` variable controls both so they are always
 *    in sync — changing one automatically changes the other.
 *
 * @feature storage-frontend-integration
 * @validates Requirements 9.1, 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 14.2, 14.5
 */

import { useState } from 'react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Separator } from '@/components/ui/separator'
import { FileStatusBadge } from '@/components/storage/file-status-badge'
import { FilePreview } from '@/components/storage/file-preview'
import { PublicVisibilityWarning } from '@/components/storage/public-visibility-warning'
import { DeleteConfirmDialog } from '@/components/storage/delete-confirm-dialog'
import { useFileDownload } from '@/hooks/use-file-download'
import { filesApi } from '@/api/services/files'
import { formatFileSize, formatDate } from '@/lib/utils'
import type { StorageFile } from '@/types/storage'

interface FileDetailsProps {
  file: StorageFile
  onDelete?: (file: StorageFile) => void
  onRestore?: (file: StorageFile) => void
}

// ── Helper: Copy text to clipboard ────────────────────────────────────────────

function CopyButton({ value, label }: { value: string; label?: string }) {
  const [copied, setCopied] = useState(false)

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(value)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    } catch {
      toast.error('Failed to copy to clipboard')
    }
  }

  return (
    <Button
      variant="outline"
      size="sm"
      onClick={handleCopy}
      aria-label={label ?? `Copy ${value}`}
      className="h-7 px-2 text-xs"
    >
      {copied ? 'Copied!' : 'Copy'}
    </Button>
  )
}

// ── Helper: Metadata row ───────────────────────────────────────────────────────

function MetaRow({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="flex flex-col gap-0.5 sm:flex-row sm:items-start sm:gap-2">
      <span className="min-w-[160px] text-sm font-medium text-muted-foreground">{label}</span>
      <span className="break-all text-sm">{children}</span>
    </div>
  )
}

// ── Main component ─────────────────────────────────────────────────────────────

export function FileDetails({ file, onDelete, onRestore }: FileDetailsProps) {
  const { download } = useFileDownload()
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [isDeleting, setIsDeleting] = useState(false)
  const [isRestoring, setIsRestoring] = useState(false)

  /**
   * isAccessible controls BOTH download and preview together.
   * Deleted and quarantined files must have both disabled simultaneously.
   * Changing this variable affects both — they cannot diverge.
   */
  const isAccessible = file.status !== 'deleted' && file.status !== 'quarantined'

  // ── Actions ────────────────────────────────────────────────────────────────

  const handleDownload = () => {
    download(file)
  }

  const handleDeleteConfirm = async () => {
    setIsDeleting(true)
    try {
      await filesApi.deleteFile(file.id)
      toast.success('File deleted successfully')
      setDeleteOpen(false)
      onDelete?.(file)
    } catch {
      toast.error('Failed to delete file')
      // Keep dialog open on failure so user can retry
    } finally {
      setIsDeleting(false)
    }
  }

  const handleRestore = async () => {
    setIsRestoring(true)
    try {
      await filesApi.restoreFile(file.id)
      toast.success('File restored successfully')
      onRestore?.(file)
    } catch {
      toast.error('Failed to restore file')
    } finally {
      setIsRestoring(false)
    }
  }

  // ── Render ─────────────────────────────────────────────────────────────────

  return (
    <div className="space-y-6">
      {/* Public visibility warning */}
      <PublicVisibilityWarning visibility={file.visibility} />

      {/* Preview — authenticated fetch when needed; blocked for deleted/quarantined */}
      {isAccessible && (
        <FilePreview file={file} disabled={!isAccessible} />
      )}

      {/* Metadata grid */}
      <div className="rounded-lg border p-4 space-y-3">
        <h3 className="text-base font-semibold">File Details</h3>
        <Separator />

        <div className="grid gap-3">
          {/* ID with copy */}
          <div className="flex flex-col gap-0.5 sm:flex-row sm:items-center sm:gap-2">
            <span className="min-w-[160px] text-sm font-medium text-muted-foreground">ID</span>
            <span className="flex items-center gap-2 text-sm font-mono break-all">
              {file.id}
              <CopyButton value={file.id} label="Copy file ID" />
            </span>
          </div>

          <MetaRow label="Tenant ID">{file.tenant_id}</MetaRow>
          <MetaRow label="Application Code">{file.application_code}</MetaRow>
          <MetaRow label="Original Filename">{file.original_file_name}</MetaRow>
          <MetaRow label="Content Type">{file.content_type}</MetaRow>
          <MetaRow label="Size">{formatFileSize(file.size_bytes)}</MetaRow>

          {file.checksum && <MetaRow label="Checksum">{file.checksum}</MetaRow>}
          {file.owner_user_id && (
            <MetaRow label="Owner / uploaded by">{file.owner_user_id}</MetaRow>
          )}

          {/* Visibility with warning badge for public */}
          <div className="flex flex-col gap-0.5 sm:flex-row sm:items-center sm:gap-2">
            <span className="min-w-[160px] text-sm font-medium text-muted-foreground">
              Visibility
            </span>
            <span className="flex items-center gap-2">
              <Badge variant={file.visibility === 'public' ? 'destructive' : 'secondary'}>
                {file.visibility}
              </Badge>
              {file.visibility === 'public' && (
                <span className="text-xs text-yellow-700 dark:text-yellow-400">
                  ⚠ Publicly accessible
                </span>
              )}
            </span>
          </div>

          {file.category && (
            <MetaRow label="Category">{file.category}</MetaRow>
          )}

          {file.entity_type && (
            <MetaRow label="Entity Type">{file.entity_type}</MetaRow>
          )}

          {file.entity_id && (
            <MetaRow label="Entity ID">{file.entity_id}</MetaRow>
          )}

          {/* Status */}
          <div className="flex flex-col gap-0.5 sm:flex-row sm:items-center sm:gap-2">
            <span className="min-w-[160px] text-sm font-medium text-muted-foreground">Status</span>
            <FileStatusBadge status={file.status} />
          </div>

          <MetaRow label="Created At">
            {formatDate(file.created_at, { dateStyle: 'medium', timeStyle: 'short' })}
          </MetaRow>

          {file.updated_at && (
            <MetaRow label="Updated At">
              {formatDate(file.updated_at, { dateStyle: 'medium', timeStyle: 'short' })}
            </MetaRow>
          )}

          {file.deleted_at && (
            <MetaRow label="Deleted At">
              {formatDate(file.deleted_at, { dateStyle: 'medium', timeStyle: 'short' })}
            </MetaRow>
          )}

          {/* Metadata key-value pairs (if present) */}
          {file.metadata && Object.keys(file.metadata).length > 0 && (
            <div className="flex flex-col gap-0.5">
              <span className="text-sm font-medium text-muted-foreground">Metadata</span>
              <div className="ml-2 space-y-1">
                {Object.entries(file.metadata).map(([key, value]) => (
                  <div key={key} className="flex gap-2 text-sm">
                    <span className="font-mono text-muted-foreground">{key}:</span>
                    <span className="break-all">{value}</span>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      </div>

      {/* Actions */}
      <div className="flex flex-wrap gap-2">
        {/* Download — disabled when file is not accessible (deleted/quarantined) */}
        <Button
          variant="default"
          onClick={handleDownload}
          disabled={!isAccessible}
          aria-disabled={!isAccessible}
        >
          Download
        </Button>

        {/* Copy ID */}
        <CopyButton value={file.id} label="Copy file ID" />

        {/* Delete — shown only when not already deleted */}
        {file.status !== 'deleted' && (
          <Button
            variant="destructive"
            onClick={() => setDeleteOpen(true)}
            isLoading={isDeleting}
          >
            Delete
          </Button>
        )}

        {/* Restore — shown only when deleted and a restore handler is provided */}
        {file.status === 'deleted' && onRestore && (
          <Button
            variant="outline"
            onClick={handleRestore}
            isLoading={isRestoring}
          >
            Restore
          </Button>
        )}
      </div>

      {/* Delete confirmation dialog */}
      <DeleteConfirmDialog
        open={deleteOpen}
        fileName={file.original_file_name}
        onConfirm={() => void handleDeleteConfirm()}
        onCancel={() => setDeleteOpen(false)}
        isLoading={isDeleting}
      />
    </div>
  )
}
