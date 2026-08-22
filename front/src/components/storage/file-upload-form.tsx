'use client'

/**
 * File upload form component.
 * Supports file picker, category, entity type/id, visibility, metadata, and upload progress.
 *
 * @feature storage-frontend-integration
 * @validates Requirements 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7, 8.8, 8.9
 */

import { useRef, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Plus, X, Loader2, Upload } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Progress } from '@/components/ui/progress'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useFileUpload } from '@/hooks/use-file-upload'
import { parseStorageError } from '@/lib/error-parser'
import { config } from '@/config'
import type { FileVisibility, UploadFileRequest } from '@/types/storage'

// ── Constants ─────────────────────────────────────────────────────────────────

const MAX_FILE_SIZE = config.upload.maxFileSizeBytes

const CATEGORIES = [
  'receipt',
  'avatar',
  'cover',
  'attachment',
  'document',
  'other',
] as const

const ENTITY_TYPES = [
  'expense',
  'group',
  'profile',
  'settlement',
  'payment_request',
  'message',
  'other',
] as const

const VISIBILITY_OPTIONS: { value: FileVisibility; label: string }[] = [
  { value: 'private', label: 'Private' },
  { value: 'tenant', label: 'Tenant' },
  { value: 'public', label: 'Public' },
]

function formatMaxSizeLabel(bytes: number): string {
  const mb = bytes / (1024 * 1024)
  if (mb >= 1) return `${mb % 1 === 0 ? mb.toFixed(0) : mb.toFixed(1)} MB`
  return `${Math.round(bytes / 1024)} KB`
}

// ── Zod schema ────────────────────────────────────────────────────────────────

const schema = z.object({
  category: z.string().optional(),
  entity_type: z.string().optional(),
  entity_id: z.string().optional(),
  visibility: z.enum(['private', 'tenant', 'public']).default('private'),
})

type FormData = z.infer<typeof schema>

// ── Props ─────────────────────────────────────────────────────────────────────

export interface FileUploadFormProps {
  onSuccess?: () => void
}

// ── Component ─────────────────────────────────────────────────────────────────

export function FileUploadForm({ onSuccess }: FileUploadFormProps) {
  // File input is uncontrolled due to browser security restrictions on file inputs
  const fileInputRef = useRef<HTMLInputElement>(null)

  // Selected file display state
  const [selectedFile, setSelectedFile] = useState<File | null>(null)
  const [fileError, setFileError] = useState<string | null>(null)

  // Metadata key-value pairs
  const [metadataEntries, setMetadataEntries] = useState<
    Array<{ key: string; value: string }>
  >([])

  // Upload error from server
  const [uploadError, setUploadError] = useState<string | null>(null)

  const { mutateAsync, isPending, uploadProgress } = useFileUpload()

  const {
    register,
    handleSubmit,
    reset,
    setValue,
    watch,
    formState: {},
  } = useForm<FormData>({
    resolver: zodResolver(schema),
    defaultValues: {
      visibility: 'private',
    },
  })

  const visibility = watch('visibility')

  // ── File selection ─────────────────────────────────────────────────────────

  function handleFileChange(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0] ?? null
    setFileError(null)
    setUploadError(null)

    if (!file) {
      setSelectedFile(null)
      return
    }

    if (file.size > MAX_FILE_SIZE) {
      setFileError(
        `File exceeds the maximum allowed size (${formatMaxSizeLabel(MAX_FILE_SIZE)}).`
      )
      setSelectedFile(null)
      // Reset the input so the user can re-select
      if (fileInputRef.current) fileInputRef.current.value = ''
      return
    }

    setSelectedFile(file)
  }

  // ── Metadata helpers ───────────────────────────────────────────────────────

  function addMetadataEntry() {
    setMetadataEntries((prev) => [...prev, { key: '', value: '' }])
  }

  function removeMetadataEntry(index: number) {
    setMetadataEntries((prev) => prev.filter((_, i) => i !== index))
  }

  function updateMetadataEntry(
    index: number,
    field: 'key' | 'value',
    val: string
  ) {
    setMetadataEntries((prev) =>
      prev.map((entry, i) => (i === index ? { ...entry, [field]: val } : entry))
    )
  }

  // ── Submit ─────────────────────────────────────────────────────────────────

  async function onSubmit(data: FormData) {
    // Client-side: require a file
    if (!selectedFile) {
      setFileError('Please select a file to upload.')
      return
    }

    // Double-check size (edge case: file could have been replaced)
    if (selectedFile.size > MAX_FILE_SIZE) {
      setFileError(
        `File exceeds the maximum allowed size (${formatMaxSizeLabel(MAX_FILE_SIZE)}).`
      )
      return
    }

    setUploadError(null)

    // Build metadata record (skip blank keys)
    const metadata: Record<string, string> = {}
    for (const entry of metadataEntries) {
      const trimmedKey = entry.key.trim()
      if (trimmedKey) {
        metadata[trimmedKey] = entry.value
      }
    }

    const request: UploadFileRequest = {
      file: selectedFile,
      category: data.category || undefined,
      entity_type: data.entity_type || undefined,
      entity_id: data.entity_id || undefined,
      visibility: data.visibility,
      metadata: Object.keys(metadata).length > 0 ? metadata : undefined,
    }

    try {
      await mutateAsync(request)
      toast.success('File uploaded successfully.')
      // Reset form state
      reset()
      setSelectedFile(null)
      setMetadataEntries([])
      if (fileInputRef.current) fileInputRef.current.value = ''
      onSuccess?.()
    } catch (err) {
      const parsed = parseStorageError(err)
      setUploadError(parsed.message)
    }
  }

  // ── Render ─────────────────────────────────────────────────────────────────

  const isUploading = isPending
  const showProgress = uploadProgress > 0 && uploadProgress < 100

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-6" noValidate>
      {/* File Picker */}
      <div className="space-y-2">
        <Label htmlFor="file-input">
          File <span className="text-destructive">*</span>
        </Label>
        <div className="flex items-center gap-3">
          <Input
            id="file-input"
            ref={fileInputRef}
            type="file"
            disabled={isUploading}
            onChange={handleFileChange}
            className="cursor-pointer file:cursor-pointer file:border-0 file:bg-transparent file:text-sm file:font-medium"
            aria-describedby={fileError ? 'file-error' : undefined}
          />
        </div>
        {selectedFile && (
          <p className="text-sm text-muted-foreground">
            {selectedFile.name} &mdash;{' '}
            {(selectedFile.size / 1024 / 1024).toFixed(2)} MB
          </p>
        )}
        {fileError && (
          <p id="file-error" className="text-sm text-destructive" role="alert">
            {fileError}
          </p>
        )}
      </div>

      {/* Category */}
      <div className="space-y-2">
        <Label htmlFor="category">Category</Label>
        <Select
          disabled={isUploading}
          onValueChange={(val) => setValue('category', val)}
        >
          <SelectTrigger id="category">
            <SelectValue placeholder="Select a category" />
          </SelectTrigger>
          <SelectContent>
            {CATEGORIES.map((cat) => (
              <SelectItem key={cat} value={cat}>
                {cat.charAt(0).toUpperCase() + cat.slice(1)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {/* Entity Type */}
      <div className="space-y-2">
        <Label htmlFor="entity_type">Entity Type</Label>
        <Select
          disabled={isUploading}
          onValueChange={(val) => setValue('entity_type', val)}
        >
          <SelectTrigger id="entity_type">
            <SelectValue placeholder="Select entity type (optional)" />
          </SelectTrigger>
          <SelectContent>
            {ENTITY_TYPES.map((type) => (
              <SelectItem key={type} value={type}>
                {type}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {/* Entity ID */}
      <div className="space-y-2">
        <Label htmlFor="entity_id">Entity ID</Label>
        <Input
          id="entity_id"
          placeholder="UUID of the related entity"
          disabled={isUploading}
          {...register('entity_id')}
        />
      </div>

      {/* Visibility */}
      <div className="space-y-2">
        <Label htmlFor="visibility">Visibility</Label>
        <Select
          disabled={isUploading}
          value={visibility}
          onValueChange={(val) =>
            setValue('visibility', val as FileVisibility)
          }
        >
          <SelectTrigger id="visibility">
            <SelectValue placeholder="Select visibility" />
          </SelectTrigger>
          <SelectContent>
            {VISIBILITY_OPTIONS.map((opt) => (
              <SelectItem key={opt.value} value={opt.value}>
                {opt.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {visibility === 'public' && (
          <p className="text-sm text-yellow-600 dark:text-yellow-400" role="status">
            ⚠ Public files are accessible without authentication.
          </p>
        )}
      </div>

      {/* Metadata Editor */}
      <div className="space-y-3">
        <div className="flex items-center justify-between">
          <Label>Metadata</Label>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={isUploading}
            onClick={addMetadataEntry}
            aria-label="Add metadata entry"
          >
            <Plus className="mr-1 h-4 w-4" />
            Add
          </Button>
        </div>

        {metadataEntries.length === 0 && (
          <p className="text-sm text-muted-foreground">
            No metadata entries. Click &ldquo;Add&rdquo; to add key-value pairs.
          </p>
        )}

        <div className="space-y-2">
          {metadataEntries.map((entry, index) => (
            <div key={index} className="flex items-center gap-2">
              <Input
                placeholder="Key"
                value={entry.key}
                disabled={isUploading}
                onChange={(e) =>
                  updateMetadataEntry(index, 'key', e.target.value)
                }
                aria-label={`Metadata key ${index + 1}`}
                className="flex-1"
              />
              <Input
                placeholder="Value"
                value={entry.value}
                disabled={isUploading}
                onChange={(e) =>
                  updateMetadataEntry(index, 'value', e.target.value)
                }
                aria-label={`Metadata value ${index + 1}`}
                className="flex-1"
              />
              <Button
                type="button"
                variant="ghost"
                size="icon"
                disabled={isUploading}
                onClick={() => removeMetadataEntry(index)}
                aria-label={`Remove metadata entry ${index + 1}`}
              >
                <X className="h-4 w-4" />
              </Button>
            </div>
          ))}
        </div>
      </div>

      {/* Upload Progress */}
      {showProgress && (
        <div className="space-y-1" role="status" aria-live="polite">
          <div className="flex justify-between text-sm text-muted-foreground">
            <span>Uploading…</span>
            <span>{uploadProgress}%</span>
          </div>
          <Progress value={uploadProgress} aria-label="Upload progress" />
        </div>
      )}

      {/* Server-side Error */}
      {uploadError && (
        <div
          className="rounded-md border border-destructive/50 bg-destructive/10 px-4 py-3 text-sm text-destructive"
          role="alert"
          aria-live="assertive"
        >
          {uploadError}
        </div>
      )}

      {/* Submit */}
      <Button
        type="submit"
        disabled={isUploading}
        className="w-full"
        aria-busy={isUploading}
      >
        {isUploading ? (
          <>
            <Loader2 className="mr-2 h-4 w-4 animate-spin" />
            Uploading…
          </>
        ) : (
          <>
            <Upload className="mr-2 h-4 w-4" />
            Upload File
          </>
        )}
      </Button>
    </form>
  )
}
