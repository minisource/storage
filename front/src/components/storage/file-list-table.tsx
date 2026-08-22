'use client';

import { MoreHorizontal } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { formatDate, formatFileSize } from '@/lib/utils';
import type { FileListResponse, StorageFile } from '@/types/storage';
import { FileStatusBadge } from './file-status-badge';
import { parseStorageError } from '@/lib/error-parser';

// ── Visibility badge ──────────────────────────────────────────────────────────

const VISIBILITY_LABELS = { private: 'Private', tenant: 'Tenant', public: 'Public' } as const;
const VISIBILITY_VARIANTS = {
  private: 'outline',
  tenant:  'secondary',
  public:  'default',
} as const satisfies Record<string, 'default' | 'secondary' | 'destructive' | 'outline'>;

// ── Column count (used for colSpan in full-width rows) ────────────────────────

const COLUMN_COUNT = 9; // filename, content_type, size, category, entity, visibility, status, created_at, actions

// ── Props ─────────────────────────────────────────────────────────────────────

interface FileListTableProps {
  data: FileListResponse | undefined;
  isLoading: boolean;
  isError: boolean;
  error: unknown;
  currentPage: number;
  pageSize: number;
  onPageChange: (page: number) => void;
  onPageSizeChange: (size: number) => void;
  onView: (file: StorageFile) => void;
  onDownload: (file: StorageFile) => void;
  onDelete: (file: StorageFile) => void;
  onRetry?: () => void;
}

// ── Sub-components ────────────────────────────────────────────────────────────

function SkeletonRows() {
  return (
    <>
      {Array.from({ length: 5 }).map((_, i) => (
        <TableRow key={i}>
          {Array.from({ length: COLUMN_COUNT }).map((__, j) => (
            <TableCell key={j}>
              <Skeleton className="h-4 w-full" />
            </TableCell>
          ))}
        </TableRow>
      ))}
    </>
  );
}

function EmptyRow() {
  return (
    <TableRow>
      <TableCell colSpan={COLUMN_COUNT} className="py-12 text-center text-muted-foreground">
        No files found
      </TableCell>
    </TableRow>
  );
}

interface ErrorRowProps {
  error: unknown;
  onRetry?: () => void;
}

function ErrorRow({ error, onRetry }: ErrorRowProps) {
  const parsed = parseStorageError(error);
  return (
    <TableRow>
      <TableCell colSpan={COLUMN_COUNT} className="py-12 text-center">
        <p className="text-destructive">{parsed.message}</p>
        {onRetry && (
          <Button variant="outline" size="sm" className="mt-3" onClick={onRetry}>
            Retry
          </Button>
        )}
      </TableCell>
    </TableRow>
  );
}

// ── Pagination controls ───────────────────────────────────────────────────────

interface PaginationProps {
  currentPage: number;
  totalPages: number;
  total: number;
  pageSize: number;
  onPageChange: (page: number) => void;
  onPageSizeChange: (size: number) => void;
}

function PaginationControls({
  currentPage,
  totalPages,
  total,
  pageSize,
  onPageChange,
  onPageSizeChange,
}: PaginationProps) {
  const PAGE_SIZES = [10, 25, 50, 100];
  const from = total === 0 ? 0 : (currentPage - 1) * pageSize + 1;
  const to = Math.min(currentPage * pageSize, total);

  return (
    <div className="flex flex-col items-center justify-between gap-3 border-t px-4 py-3 sm:flex-row">
      {/* Row count info */}
      <p className="text-sm text-muted-foreground">
        {total === 0 ? 'No results' : `${from}–${to} of ${total}`}
      </p>

      <div className="flex items-center gap-4">
        {/* Page size selector */}
        <div className="flex items-center gap-2">
          <span className="text-sm text-muted-foreground">Rows per page</span>
          <Select
            value={String(pageSize)}
            onValueChange={(val) => onPageSizeChange(Number(val))}
          >
            <SelectTrigger className="h-8 w-[70px]">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {PAGE_SIZES.map((s) => (
                <SelectItem key={s} value={String(s)}>
                  {s}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        {/* Page navigation */}
        <div className="flex items-center gap-1">
          <Button
            variant="outline"
            size="sm"
            onClick={() => onPageChange(1)}
            disabled={currentPage <= 1}
          >
            «
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() => onPageChange(currentPage - 1)}
            disabled={currentPage <= 1}
          >
            ‹
          </Button>
          <span className="px-2 text-sm">
            {currentPage} / {totalPages || 1}
          </span>
          <Button
            variant="outline"
            size="sm"
            onClick={() => onPageChange(currentPage + 1)}
            disabled={currentPage >= totalPages}
          >
            ›
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() => onPageChange(totalPages)}
            disabled={currentPage >= totalPages}
          >
            »
          </Button>
        </div>
      </div>
    </div>
  );
}

// ── File row ──────────────────────────────────────────────────────────────────

interface FileRowProps {
  file: StorageFile;
  onView: (file: StorageFile) => void;
  onDownload: (file: StorageFile) => void;
  onDelete: (file: StorageFile) => void;
}

function FileRow({ file, onView, onDownload, onDelete }: FileRowProps) {
  function handleCopyId() {
    void navigator.clipboard.writeText(file.id);
  }

  return (
    <TableRow>
      {/* Filename */}
      <TableCell className="max-w-[200px] truncate font-medium" title={file.original_file_name}>
        {file.original_file_name}
      </TableCell>

      {/* Content type */}
      <TableCell className="text-muted-foreground">{file.content_type}</TableCell>

      {/* Size */}
      <TableCell className="whitespace-nowrap">{formatFileSize(file.size_bytes)}</TableCell>

      {/* Category */}
      <TableCell className="text-muted-foreground">{file.category ?? '—'}</TableCell>

      {/* Entity type / ID */}
      <TableCell className="text-muted-foreground">
        {file.entity_type ? (
          <span>
            {file.entity_type}
            {file.entity_id ? <span className="opacity-60"> / {file.entity_id}</span> : null}
          </span>
        ) : (
          '—'
        )}
      </TableCell>

      {/* Visibility */}
      <TableCell>
        <Badge variant={VISIBILITY_VARIANTS[file.visibility]}>
          {VISIBILITY_LABELS[file.visibility]}
        </Badge>
      </TableCell>

      {/* Status */}
      <TableCell>
        <FileStatusBadge status={file.status} />
      </TableCell>

      {/* Created at */}
      <TableCell className="whitespace-nowrap text-muted-foreground">
        {formatDate(file.created_at)}
      </TableCell>

      {/* Actions */}
      <TableCell>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="icon" aria-label="File actions">
              <MoreHorizontal className="h-4 w-4" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem onClick={() => onView(file)}>View details</DropdownMenuItem>
            <DropdownMenuItem onClick={() => onDownload(file)}>Download</DropdownMenuItem>
            <DropdownMenuItem onClick={handleCopyId}>Copy ID</DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              onClick={() => onDelete(file)}
              className="text-destructive focus:text-destructive"
            >
              Delete
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </TableCell>
    </TableRow>
  );
}

// ── Main component ────────────────────────────────────────────────────────────

export function FileListTable({
  data,
  isLoading,
  isError,
  error,
  currentPage,
  pageSize,
  onPageChange,
  onPageSizeChange,
  onView,
  onDownload,
  onDelete,
  onRetry,
}: FileListTableProps) {
  const files = data?.data ?? [];
  const meta = data?.meta;

  function renderBody() {
    if (isLoading) return <SkeletonRows />;
    if (isError) return <ErrorRow error={error} onRetry={onRetry} />;
    if (files.length === 0) return <EmptyRow />;

    return files.map((file) => (
      <FileRow
        key={file.id}
        file={file}
        onView={onView}
        onDownload={onDownload}
        onDelete={onDelete}
      />
    ));
  }

  return (
    <div className="rounded-md border">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Filename</TableHead>
            <TableHead>Content type</TableHead>
            <TableHead>Size</TableHead>
            <TableHead>Category</TableHead>
            <TableHead>Entity</TableHead>
            <TableHead>Visibility</TableHead>
            <TableHead>Status</TableHead>
            <TableHead>Created at</TableHead>
            <TableHead className="w-[50px]" />
          </TableRow>
        </TableHeader>
        <TableBody>{renderBody()}</TableBody>
      </Table>

      {meta && (
        <PaginationControls
          currentPage={currentPage}
          totalPages={meta.total_pages}
          total={meta.total}
          pageSize={pageSize}
          onPageChange={onPageChange}
          onPageSizeChange={onPageSizeChange}
        />
      )}
    </div>
  );
}
