'use client'

import { useRouter } from 'next/navigation'
import { ArrowLeft } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { FileUploadForm } from '@/components/storage/file-upload-form'

export default function UploadPage() {
  const router = useRouter()

  return (
    <div className="mx-auto max-w-2xl space-y-6">
      <div className="flex items-center gap-4">
        <Button
          variant="ghost"
          size="icon"
          onClick={() => router.back()}
          aria-label="Go back"
        >
          <ArrowLeft className="h-4 w-4" />
        </Button>
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Upload File</h1>
          <p className="text-muted-foreground">Upload a new file to the storage service</p>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>File Details</CardTitle>
          <CardDescription>
            Select a file and provide metadata for categorization
          </CardDescription>
        </CardHeader>
        <CardContent>
          <FileUploadForm onSuccess={() => router.push('/files')} />
        </CardContent>
      </Card>
    </div>
  )
}
