export type Language = 'fa' | 'en'

export const translations = {
  fa: {
    // Common
    'common.loading': 'در حال بارگذاری...',
    'common.error': 'خطا',
    'common.retry': 'تلاش مجدد',
    'common.cancel': 'لغو',
    'common.confirm': 'تأیید',
    'common.delete': 'حذف',
    'common.restore': 'بازیابی',
    'common.download': 'دانلود',
    'common.upload': 'آپلود',
    'common.save': 'ذخیره',
    'common.close': 'بستن',
    'common.copy': 'کپی',
    'common.copied': 'کپی شد',
    'common.search': 'جستجو',
    'common.filter': 'فیلتر',
    'common.noData': 'داده‌ای یافت نشد',
    // Auth
    'auth.login': 'ورود',
    'auth.logout': 'خروج',
    'auth.email': 'ایمیل',
    'auth.password': 'رمز عبور',
    'auth.otp': 'کد یکبار مصرف',
    'auth.rememberMe': 'مرا به خاطر بسپار',
    // File
    'file.name': 'نام فایل',
    'file.size': 'حجم',
    'file.type': 'نوع',
    'file.status': 'وضعیت',
    'file.visibility': 'سطح دسترسی',
    'file.category': 'دسته‌بندی',
    'file.uploadedAt': 'تاریخ آپلود',
    'file.owner': 'مالک',
    'file.actions': 'عملیات',
    // Visibility
    'visibility.private': 'خصوصی',
    'visibility.tenant': 'سازمانی',
    'visibility.public': 'عمومی',
    'visibility.publicWarning': 'این فایل برای همه قابل دسترسی است',
    // Status badges
    'status.uploading': 'در حال آپلود',
    'status.uploaded': 'آپلود شده',
    'status.processing': 'در حال پردازش',
    'status.available': 'موجود',
    'status.failed': 'ناموفق',
    'status.deleted': 'حذف شده',
    'status.quarantined': 'قرنطینه',
    // Delete
    'delete.confirm.title': 'حذف فایل',
    'delete.confirm.message': 'آیا مطمئن هستید که می‌خواهید این فایل را حذف کنید؟',
    'delete.confirm.warning': 'این عملیات قابل بازگشت است',
    // Errors
    'error.permissionDenied': 'دسترسی غیرمجاز',
    'error.networkError': 'خطای شبکه',
    // Storage errors
    'storage_file_not_found': 'فایل مورد نظر یافت نشد',
    'storage_file_deleted': 'این فایل حذف شده است',
    'storage_access_denied': 'دسترسی غیرمجاز',
    'storage_tenant_required': 'شناسه مستاجر الزامی است',
    'storage_application_required': 'کد اپلیکیشن الزامی است',
    'storage_invalid_file_type': 'نوع فایل مجاز نیست',
    'storage_invalid_file_extension': 'پسوند فایل مجاز نیست',
    'storage_file_too_large': 'حجم فایل از حد مجاز بیشتر است',
    'storage_upload_failed': 'بارگذاری فایل با خطا مواجه شد',
    'storage_download_failed': 'دانلود فایل با خطا مواجه شد',
    'storage_provider_unavailable': 'سرویس ذخیره‌سازی در دسترس نیست',
    'storage_invalid_visibility': 'سطح دسترسی فایل نامعتبر است',
    'storage_invalid_category': 'دسته‌بندی فایل نامعتبر است',
    'storage_path_traversal_detected': 'درخواست غیرمجاز تشخیص داده شد',
    'storage_metadata_invalid': 'متادیتای فایل نامعتبر است',
    'storage_auth_required': 'احراز هویت لازم است',
  },
  en: {
    // Common
    'common.loading': 'Loading...',
    'common.error': 'Error',
    'common.retry': 'Retry',
    'common.cancel': 'Cancel',
    'common.confirm': 'Confirm',
    'common.delete': 'Delete',
    'common.restore': 'Restore',
    'common.download': 'Download',
    'common.upload': 'Upload',
    'common.save': 'Save',
    'common.close': 'Close',
    'common.copy': 'Copy',
    'common.copied': 'Copied',
    'common.search': 'Search',
    'common.filter': 'Filter',
    'common.noData': 'No data found',
    // Auth
    'auth.login': 'Login',
    'auth.logout': 'Logout',
    'auth.email': 'Email',
    'auth.password': 'Password',
    'auth.otp': 'OTP Code',
    'auth.rememberMe': 'Remember me',
    // File
    'file.name': 'Filename',
    'file.size': 'Size',
    'file.type': 'Type',
    'file.status': 'Status',
    'file.visibility': 'Visibility',
    'file.category': 'Category',
    'file.uploadedAt': 'Upload Date',
    'file.owner': 'Owner',
    'file.actions': 'Actions',
    // Visibility
    'visibility.private': 'Private',
    'visibility.tenant': 'Tenant',
    'visibility.public': 'Public',
    'visibility.publicWarning': 'This file is publicly accessible without authentication',
    // Status badges
    'status.uploading': 'Uploading',
    'status.uploaded': 'Uploaded',
    'status.processing': 'Processing',
    'status.available': 'Available',
    'status.failed': 'Failed',
    'status.deleted': 'Deleted',
    'status.quarantined': 'Quarantined',
    // Delete
    'delete.confirm.title': 'Delete File',
    'delete.confirm.message': 'Are you sure you want to delete this file?',
    'delete.confirm.warning': 'This action can be reversed',
    // Errors
    'error.permissionDenied': 'Permission denied',
    'error.networkError': 'Network error',
    // Storage errors
    'storage_file_not_found': 'File not found',
    'storage_file_deleted': 'This file has been deleted',
    'storage_access_denied': 'Access denied',
    'storage_tenant_required': 'Tenant ID is required',
    'storage_application_required': 'Application code is required',
    'storage_invalid_file_type': 'File type is not allowed',
    'storage_invalid_file_extension': 'File extension is not allowed',
    'storage_file_too_large': 'File exceeds the maximum allowed size',
    'storage_upload_failed': 'File upload failed',
    'storage_download_failed': 'File download failed',
    'storage_provider_unavailable': 'Storage provider is unavailable',
    'storage_invalid_visibility': 'Invalid file visibility',
    'storage_invalid_category': 'Invalid file category',
    'storage_path_traversal_detected': 'Unauthorized path detected',
    'storage_metadata_invalid': 'Invalid file metadata',
    'storage_auth_required': 'Authentication required',
  },
} as const

export type TranslationKey = keyof typeof translations.fa

/**
 * Humanize a missing key instead of rendering the raw dotted key in the UI,
 * e.g. 'file.visibility' -> 'Visibility'. Keeps untranslated labels readable
 * and matches the fallback behavior of auth/front.
 */
function humanizeKey(key: string): string {
  const lastPart = key.split('.').pop() || key;
  return lastPart.replace(/([A-Z])/g, ' $1').replace(/^./, (str) => str.toUpperCase()).trim()
}

export function t(key: TranslationKey, lang: Language = 'fa'): string {
  return (translations[lang] as Record<string, string>)[key] ?? humanizeKey(key)
}
