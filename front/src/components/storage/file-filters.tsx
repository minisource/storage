'use client';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import type { FileFilter, FileStatus, FileVisibility } from '@/types/storage';

interface FileFiltersProps {
  filters: FileFilter;
  onChange: (filters: FileFilter) => void;
}

const FILE_STATUSES: FileStatus[] = [
  'uploading',
  'uploaded',
  'processing',
  'available',
  'failed',
  'deleted',
  'quarantined',
];

const FILE_VISIBILITIES: FileVisibility[] = ['private', 'tenant', 'public'];

const STATUS_LABELS: Record<FileStatus, string> = {
  uploading:   'Uploading',
  uploaded:    'Uploaded',
  processing:  'Processing',
  available:   'Available',
  failed:      'Failed',
  deleted:     'Deleted',
  quarantined: 'Quarantined',
};

const VISIBILITY_LABELS: Record<FileVisibility, string> = {
  private: 'Private',
  tenant:  'Tenant',
  public:  'Public',
};

/** Sentinel value used in the Select to represent "no filter selected" */
const ALL_SENTINEL = '__all__';

export function FileFilters({ filters, onChange }: FileFiltersProps) {
  function set(patch: Partial<FileFilter>) {
    onChange({ ...filters, ...patch });
  }

  function clearFilters() {
    onChange({});
  }

  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
      {/* Search */}
      <div className="space-y-1">
        <Label htmlFor="filter-search">Search</Label>
        <Input
          id="filter-search"
          placeholder="Search filenames…"
          value={filters.search ?? ''}
          onChange={(e) => set({ search: e.target.value || undefined })}
        />
      </div>

      {/* Application code (admin filter) */}
      <div className="space-y-1">
        <Label htmlFor="filter-app-code">Application code</Label>
        <Input
          id="filter-app-code"
          placeholder="e.g. storage-admin"
          value={filters.application_code ?? ''}
          onChange={(e) => set({ application_code: e.target.value || undefined })}
        />
      </div>

      {/* Status */}
      <div className="space-y-1">
        <Label htmlFor="filter-status">Status</Label>
        <Select
          value={filters.status ?? ALL_SENTINEL}
          onValueChange={(val) =>
            set({ status: val === ALL_SENTINEL ? undefined : (val as FileStatus) })
          }
        >
          <SelectTrigger id="filter-status">
            <SelectValue placeholder="All statuses" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL_SENTINEL}>All statuses</SelectItem>
            {FILE_STATUSES.map((s) => (
              <SelectItem key={s} value={s}>
                {STATUS_LABELS[s]}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {/* Visibility */}
      <div className="space-y-1">
        <Label htmlFor="filter-visibility">Visibility</Label>
        <Select
          value={filters.visibility ?? ALL_SENTINEL}
          onValueChange={(val) =>
            set({ visibility: val === ALL_SENTINEL ? undefined : (val as FileVisibility) })
          }
        >
          <SelectTrigger id="filter-visibility">
            <SelectValue placeholder="All visibilities" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL_SENTINEL}>All visibilities</SelectItem>
            {FILE_VISIBILITIES.map((v) => (
              <SelectItem key={v} value={v}>
                {VISIBILITY_LABELS[v]}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {/* Category */}
      <div className="space-y-1">
        <Label htmlFor="filter-category">Category</Label>
        <Input
          id="filter-category"
          placeholder="e.g. avatar"
          value={filters.category ?? ''}
          onChange={(e) => set({ category: e.target.value || undefined })}
        />
      </div>

      {/* Entity type */}
      <div className="space-y-1">
        <Label htmlFor="filter-entity-type">Entity type</Label>
        <Input
          id="filter-entity-type"
          placeholder="e.g. user"
          value={filters.entity_type ?? ''}
          onChange={(e) => set({ entity_type: e.target.value || undefined })}
        />
      </div>

      {/* Entity ID */}
      <div className="space-y-1">
        <Label htmlFor="filter-entity-id">Entity ID</Label>
        <Input
          id="filter-entity-id"
          placeholder="e.g. 123"
          value={filters.entity_id ?? ''}
          onChange={(e) => set({ entity_id: e.target.value || undefined })}
        />
      </div>

      {/* MIME type */}
      <div className="space-y-1">
        <Label htmlFor="filter-mime">MIME type</Label>
        <Input
          id="filter-mime"
          placeholder="e.g. image/png"
          value={filters.mime_type ?? ''}
          onChange={(e) => set({ mime_type: e.target.value || undefined })}
        />
      </div>

      {/* From date */}
      <div className="space-y-1">
        <Label htmlFor="filter-from-date">From date</Label>
        <Input
          id="filter-from-date"
          type="date"
          value={filters.from_date ?? ''}
          onChange={(e) => set({ from_date: e.target.value || undefined })}
        />
      </div>

      {/* To date */}
      <div className="space-y-1">
        <Label htmlFor="filter-to-date">To date</Label>
        <Input
          id="filter-to-date"
          type="date"
          value={filters.to_date ?? ''}
          onChange={(e) => set({ to_date: e.target.value || undefined })}
        />
      </div>

      {/* Clear button */}
      <div className="flex items-end">
        <Button variant="outline" onClick={clearFilters} className="w-full">
          Clear filters
        </Button>
      </div>
    </div>
  );
}
