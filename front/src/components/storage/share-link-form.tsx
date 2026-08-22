'use client'

/**
 * Create temporary download URL (signed/expiring) for a file.
 * Uses Storage backend GET /files/:id/url via Gateway.
 */

import { useState } from 'react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { filesApi } from '@/api/services/files'
import { parseStorageError } from '@/lib/error-parser'

interface ShareLinkFormProps {
  fileId: string
}

const EXPIRY_OPTIONS = [
  { label: '1 hour', seconds: 3600 },
  { label: '6 hours', seconds: 6 * 3600 },
  { label: '24 hours', seconds: 24 * 3600 },
  { label: '7 days', seconds: 7 * 24 * 3600 },
]

export function ShareLinkForm({ fileId }: ShareLinkFormProps) {
  const [expiresSeconds, setExpiresSeconds] = useState(3600)
  const [url, setUrl] = useState<string | null>(null)
  const [expires, setExpires] = useState<number | null>(null)
  const [isLoading, setIsLoading] = useState(false)

  const handleCreate = async () => {
    setIsLoading(true)
    try {
      const result = await filesApi.createSignedUrl(fileId, {
        expires_seconds: expiresSeconds,
      })
      if (!result.url) {
        toast.error('Backend did not return a URL')
        return
      }
      setUrl(result.url)
      setExpires(result.expires)
      toast.success('Download URL created')
    } catch (err) {
      toast.error(parseStorageError(err).message)
    } finally {
      setIsLoading(false)
    }
  }

  const handleCopy = async () => {
    if (!url) return
    try {
      await navigator.clipboard.writeText(url)
      toast.success('URL copied')
    } catch {
      toast.error('Failed to copy')
    }
  }

  return (
    <div className="space-y-4">
      <div className="space-y-2">
        <Label htmlFor="expires">Expiration</Label>
        <select
          id="expires"
          className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
          value={expiresSeconds}
          onChange={(e) => setExpiresSeconds(Number(e.target.value))}
        >
          {EXPIRY_OPTIONS.map((opt) => (
            <option key={opt.seconds} value={opt.seconds}>
              {opt.label}
            </option>
          ))}
        </select>
      </div>

      <Button type="button" onClick={() => void handleCreate()} isLoading={isLoading}>
        Create download URL
      </Button>

      {url && (
        <div className="space-y-2">
          <Label htmlFor="signed-url">URL</Label>
          <div className="flex gap-2">
            <Input id="signed-url" readOnly value={url} className="font-mono text-xs" />
            <Button type="button" variant="outline" onClick={() => void handleCopy()}>
              Copy
            </Button>
          </div>
          {expires != null && (
            <p className="text-xs text-muted-foreground">
              Expires in {expires} seconds from creation
            </p>
          )}
        </div>
      )}
    </div>
  )
}
