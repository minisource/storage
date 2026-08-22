/**
 * Storage error parser.
 * Maps known storage error codes to localised human-readable messages.
 *
 * @feature storage-frontend-integration
 * @validates Requirements 13.1, 8.7, 8.8, 8.9
 */

import type { AxiosError } from 'axios'
import type { ApiError } from '@/types/common'
import { resolveLanguage } from '@/shared/i18n/language'

// ── Error codes ───────────────────────────────────────────────────────────────

export type StorageErrorCode =
  | 'storage_file_not_found'
  | 'storage_file_deleted'
  | 'storage_access_denied'
  | 'storage_tenant_required'
  | 'storage_application_required'
  | 'storage_invalid_file_type'
  | 'storage_invalid_file_extension'
  | 'storage_file_too_large'
  | 'storage_upload_failed'
  | 'storage_download_failed'
  | 'storage_provider_unavailable'
  | 'storage_invalid_visibility'
  | 'storage_invalid_category'
  | 'storage_path_traversal_detected'
  | 'storage_metadata_invalid'
  | 'storage_auth_required'

export const storageErrorCodes: StorageErrorCode[] = [
  'storage_file_not_found',
  'storage_file_deleted',
  'storage_access_denied',
  'storage_tenant_required',
  'storage_application_required',
  'storage_invalid_file_type',
  'storage_invalid_file_extension',
  'storage_file_too_large',
  'storage_upload_failed',
  'storage_download_failed',
  'storage_provider_unavailable',
  'storage_invalid_visibility',
  'storage_invalid_category',
  'storage_path_traversal_detected',
  'storage_metadata_invalid',
  'storage_auth_required',
]

// Keep backward-compatible alias
export const STORAGE_ERROR_CODES = storageErrorCodes

export interface ParsedStorageError {
  code: StorageErrorCode | string
  message: string // localised
  status?: number
  details?: Record<string, unknown>
}

type MessageMap = { fa: string; en: string }

/** Localised messages for every known storage error code. */
export const storageErrorMessages: Record<StorageErrorCode, MessageMap> = {
  storage_file_not_found: {
    fa: 'فایل مورد نظر یافت نشد',
    en: 'File not found',
  },
  storage_file_deleted: {
    fa: 'این فایل حذف شده است',
    en: 'This file has been deleted',
  },
  storage_access_denied: {
    fa: 'دسترسی غیرمجاز',
    en: 'Access denied',
  },
  storage_tenant_required: {
    fa: 'شناسه مستاجر الزامی است',
    en: 'Tenant ID is required',
  },
  storage_application_required: {
    fa: 'کد اپلیکیشن الزامی است',
    en: 'Application code is required',
  },
  storage_invalid_file_type: {
    fa: 'نوع فایل مجاز نیست',
    en: 'File type is not allowed',
  },
  storage_invalid_file_extension: {
    fa: 'پسوند فایل مجاز نیست',
    en: 'File extension is not allowed',
  },
  storage_file_too_large: {
    fa: 'حجم فایل از حد مجاز بیشتر است',
    en: 'File exceeds the maximum allowed size',
  },
  storage_upload_failed: {
    fa: 'بارگذاری فایل با خطا مواجه شد',
    en: 'File upload failed',
  },
  storage_download_failed: {
    fa: 'دانلود فایل با خطا مواجه شد',
    en: 'File download failed',
  },
  storage_provider_unavailable: {
    fa: 'سرویس ذخیره‌سازی در دسترس نیست',
    en: 'Storage provider is unavailable',
  },
  storage_invalid_visibility: {
    fa: 'سطح دسترسی فایل نامعتبر است',
    en: 'Invalid file visibility',
  },
  storage_invalid_category: {
    fa: 'دسته‌بندی فایل نامعتبر است',
    en: 'Invalid file category',
  },
  storage_path_traversal_detected: {
    fa: 'درخواست غیرمجاز تشخیص داده شد',
    en: 'Unauthorized path detected',
  },
  storage_metadata_invalid: {
    fa: 'متادیتای فایل نامعتبر است',
    en: 'Invalid file metadata',
  },
  storage_auth_required: {
    fa: 'احراز هویت لازم است',
    en: 'Authentication required',
  },
}

function genericMessage(status: number | undefined, lang: 'fa' | 'en'): string {
  if (!status) return lang === 'fa' ? 'خطای ناشناخته' : 'An unknown error occurred'
  return lang === 'fa'
    ? `خطا با کد ${status} رخ داد`
    : `An error occurred (HTTP ${status})`
}

/**
 * Parse a storage error (from Axios, ApiError shape, or ParsedStorageError) into a
 * structured object with a localised message.
 */
export function parseStorageError(
  error: AxiosError | ApiError | ParsedStorageError | unknown,
  lang: 'fa' | 'en' = resolveLanguage()
): ParsedStorageError {
  // Already parsed (has code + message but no axios response property)
  if (
    error &&
    typeof error === 'object' &&
    'code' in (error as object) &&
    'message' in (error as object) &&
    !('response' in (error as object))
  ) {
    const e = error as ParsedStorageError
    const message =
      storageErrorMessages[e.code as StorageErrorCode]?.[lang] ||
      e.message ||
      genericMessage(e.status, lang)
    return { ...e, message }
  }

  // Axios error — has a .response property
  if (error && typeof error === 'object' && 'response' in (error as object)) {
    const axiosErr = error as AxiosError<{
      code?: string
      message?: string
      details?: Record<string, unknown>
    }>
    const status = axiosErr.response?.status
    const code = axiosErr.response?.data?.code ?? axiosErr.code ?? 'unknown'
    const details = axiosErr.response?.data?.details
    const message =
      storageErrorMessages[code as StorageErrorCode]?.[lang] ??
      axiosErr.response?.data?.message ??
      genericMessage(status, lang)
    return { code, message, status, details }
  }

  // Unknown / plain Error
  const message =
    error instanceof Error ? error.message : genericMessage(undefined, lang)
  return { code: 'unknown', message }
}
