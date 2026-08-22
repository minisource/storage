'use client'

/**
 * File preview — images (jpeg, png, webp, gif) and PDFs.
 * Fetches blob via authenticated download when no public download_url exists.
 *
 * Security: preview suppressed for deleted/quarantined files.
 */

import { useEffect, useState } from 'react'
import { filesApi } from '@/api/services/files'
import type { StorageFile } from '@/types/storage'

interface FilePreviewProps {
  file: StorageFile
  blobUrl?: string
  disabled?: boolean
}

const PREVIEWABLE_IMAGES = new Set([
  'image/jpeg',
  'image/png',
  'image/webp',
  'image/gif',
])
const PREVIEWABLE_PDF = 'application/pdf'

function isPreviewable(contentType: string): boolean {
  return PREVIEWABLE_IMAGES.has(contentType) || contentType === PREVIEWABLE_PDF
}

export function FilePreview({
  file,
  blobUrl,
  disabled = false,
}: FilePreviewProps) {
  const [objectUrl, setObjectUrl] = useState<string | null>(blobUrl ?? null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (disabled || !isPreviewable(file.content_type)) {
      return
    }

    // Prefer explicit blobUrl from caller; never trust download_url for private files
    if (blobUrl) {
      setObjectUrl(blobUrl)
      return
    }
    // Public files may use an explicit public download_url; private/tenant always auth-download
    if (file.visibility === 'public' && file.download_url) {
      setObjectUrl(file.download_url)
      return
    }

    let revoked: string | null = null
    let cancelled = false

    async function load() {
      setLoading(true)
      setError(null)
      try {
        // Authenticated blob download — required for private/tenant files
        const blob = await filesApi.downloadFile(file.id)
        if (cancelled) return
        const url = URL.createObjectURL(blob)
        revoked = url
        setObjectUrl(url)
      } catch {
        if (!cancelled) setError('Preview unavailable')
      } finally {
        if (!cancelled) setLoading(false)
      }
    }

    void load()

    return () => {
      cancelled = true
      if (revoked) URL.revokeObjectURL(revoked)
    }
  }, [
    file.id,
    file.content_type,
    file.download_url,
    file.visibility,
    blobUrl,
    disabled,
  ])

  if (disabled) {
    return null
  }

  if (!isPreviewable(file.content_type)) {
    return null
  }

  if (loading) {
    return (
      <div className="flex h-40 items-center justify-center rounded-lg border bg-muted/50 text-sm text-muted-foreground">
        Loading preview…
      </div>
    )
  }

  if (error || !objectUrl) {
    return error ? (
      <div className="rounded-lg border p-4 text-sm text-muted-foreground">
        {error}
      </div>
    ) : null
  }

  if (PREVIEWABLE_IMAGES.has(file.content_type)) {
    return (
      <div className="overflow-hidden rounded-lg border bg-muted/50">
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img
          src={objectUrl}
          alt={file.original_file_name}
          className="max-h-96 w-full object-contain"
        />
      </div>
    )
  }

  if (file.content_type === PREVIEWABLE_PDF) {
    return (
      <div className="overflow-hidden rounded-lg border">
        <iframe
          src={objectUrl}
          title={file.original_file_name}
          className="h-96 w-full"
          sandbox="allow-same-origin"
        />
      </div>
    )
  }

  return null
}
