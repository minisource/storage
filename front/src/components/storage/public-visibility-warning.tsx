'use client';

/**
 * Public visibility warning banner.
 * Required by Property 10 (Requirement 12.3, 14.6):
 * when a file has visibility === 'public', this warning MUST be visible.
 */
import type { FileVisibility } from '@/types/storage';

interface PublicVisibilityWarningProps {
  visibility: FileVisibility;
}

export function PublicVisibilityWarning({ visibility }: PublicVisibilityWarningProps) {
  if (visibility !== 'public') return null;

  return (
    <div
      role="alert"
      className="rounded-md border border-yellow-400 bg-yellow-50 px-4 py-3 text-sm text-yellow-800 dark:border-yellow-600 dark:bg-yellow-900/20 dark:text-yellow-200"
    >
      ⚠️ This file is publicly accessible without authentication.
    </div>
  );
}
