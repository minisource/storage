'use client'

import { HardDrive, Files, AlertCircle } from 'lucide-react'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { Button } from '@/components/ui/button'
import { useStorageUsage } from '@/hooks/use-storage-usage'
import { useTenant } from '@/hooks/use-tenant'
import { formatFileSize } from '@/lib/utils'
import { parseStorageError } from '@/lib/error-parser'
import Link from 'next/link'

export default function DashboardPage() {
  const { activeTenantId, activeTenantName, hasTenant } = useTenant()
  const { data, isLoading, isError, error, refetch } = useStorageUsage()

  const totalBytes = data?.total_bytes ?? data?.used_bytes ?? 0
  const fileCount = data?.file_count ?? 0

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Dashboard</h1>
        <p className="text-muted-foreground">
          Storage usage overview
          {activeTenantName ? ` — ${activeTenantName}` : ''}
        </p>
      </div>

      {!hasTenant && (
        <div className="rounded-lg border border-dashed p-8 text-center text-muted-foreground">
          Select a tenant to view storage usage.
        </div>
      )}

      {hasTenant && isLoading && (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <Skeleton className="h-32" />
          <Skeleton className="h-32" />
          <Skeleton className="h-32" />
        </div>
      )}

      {hasTenant && isError && (
        <div className="rounded-lg border border-destructive/50 p-6 text-center">
          <AlertCircle className="mx-auto mb-2 h-8 w-8 text-destructive" />
          <p className="text-destructive">{parseStorageError(error).message}</p>
          <Button variant="outline" className="mt-3" onClick={() => void refetch()}>
            Retry
          </Button>
        </div>
      )}

      {hasTenant && data && (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium">Used storage</CardTitle>
              <HardDrive className="h-4 w-4 text-muted-foreground" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{formatFileSize(totalBytes)}</div>
              {data.max_bytes != null && data.max_bytes > 0 && (
                <p className="text-xs text-muted-foreground">
                  of {formatFileSize(data.max_bytes)}
                  {data.usage_percentage != null
                    ? ` (${data.usage_percentage.toFixed(1)}%)`
                    : ''}
                </p>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium">File count</CardTitle>
              <Files className="h-4 w-4 text-muted-foreground" />
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{fileCount}</div>
              <p className="text-xs text-muted-foreground">Tenant: {activeTenantId}</p>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="text-sm font-medium">Quick actions</CardTitle>
              <CardDescription>Manage files for this tenant</CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-2">
              <Button asChild variant="outline" size="sm">
                <Link href="/files">Browse files</Link>
              </Button>
              <Button asChild size="sm">
                <Link href="/files/upload">Upload file</Link>
              </Button>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  )
}
