/**
 * Central application configuration.
 * All env vars are read here — never import process.env directly in other files.
 *
 * Gateway-first:
 *   Storage API = {API_BASE_URL}{STORAGE_API_PATH}
 *   Auth API    = {API_BASE_URL}{AUTH_API_PATH}
 *
 * Example:
 *   http://127.0.0.1:9000/v1/storage
 *   http://127.0.0.1:9000/v1/auth
 */

function trimTrailingSlash(value: string): string {
  return value.replace(/\/+$/, '')
}

function ensureLeadingSlash(value: string): string {
  if (!value) return ''
  return value.startsWith('/') ? value : `/${value}`
}

/**
 * Resolve Gateway root URL.
 * Supports legacy NEXT_PUBLIC_GATEWAY_URL (may include /v1 suffix).
 */
function resolveApiBaseUrl(): string {
  const explicit = process.env.NEXT_PUBLIC_API_BASE_URL
  if (explicit) return trimTrailingSlash(explicit)

  const legacyGateway = process.env.NEXT_PUBLIC_GATEWAY_URL
  if (legacyGateway) {
    // Strip trailing /v1 or /v1/storage if present so base is gateway root
    return trimTrailingSlash(
      legacyGateway.replace(/\/v1\/storage\/?$/i, '').replace(/\/v1\/?$/i, '')
    )
  }

  return 'http://127.0.0.1:9000'
}

const apiBaseUrl = resolveApiBaseUrl()
const storageApiPath = ensureLeadingSlash(
  process.env.NEXT_PUBLIC_STORAGE_API_PATH ?? '/v1/storage'
)
const authApiPath = ensureLeadingSlash(
  process.env.NEXT_PUBLIC_AUTH_API_PATH ?? '/v1/auth'
)

export const config = {
  api: {
    /** Gateway root, e.g. http://127.0.0.1:9000 */
    baseUrl: apiBaseUrl,
    /** Storage path on gateway, e.g. /v1/storage */
    storagePath: storageApiPath,
    /** Auth path on gateway, e.g. /v1/auth */
    authPath: authApiPath,
    /** Effective Storage base: {baseUrl}{storagePath} */
    storageBaseUrl: `${apiBaseUrl}${storageApiPath}`,
    /** Effective Auth base: {baseUrl}{authPath} */
    authBaseUrl: `${apiBaseUrl}${authApiPath}`,
    /**
     * Optional direct Storage backend URL for local dev only.
     * When set, storage requests bypass Gateway. Documented; not default.
     */
    directStorageUrl: process.env.NEXT_PUBLIC_DIRECT_STORAGE_URL
      ? trimTrailingSlash(process.env.NEXT_PUBLIC_DIRECT_STORAGE_URL)
      : null,
    timeout: Number(process.env.NEXT_PUBLIC_API_TIMEOUT) || 30_000,
  },
  app: {
    name: process.env.NEXT_PUBLIC_APP_NAME ?? 'Minisource Storage',
    code:
      process.env.NEXT_PUBLIC_APPLICATION_CODE ??
      process.env.NEXT_PUBLIC_APP_CODE ??
      'storage-admin',
    url: process.env.NEXT_PUBLIC_APP_URL ?? 'http://localhost:3001',
  },
  defaultLanguage: (process.env.NEXT_PUBLIC_DEFAULT_LANGUAGE ?? 'fa') as 'fa' | 'en',
  upload: {
    maxFileSizeBytes: Number(process.env.NEXT_PUBLIC_MAX_FILE_SIZE_BYTES) || 50 * 1024 * 1024,
  },
} as const

export type AppConfig = typeof config

/** Build a Storage API path: /v1/storage + /files → /v1/storage/files */
export function storagePath(path = ''): string {
  if (config.api.directStorageUrl) {
    // Direct backend uses /api/v1 prefix
    const p = path.startsWith('/') ? path : path ? `/${path}` : ''
    return `/api/v1${p}`
  }
  const base = config.api.storagePath
  if (!path) return base
  const p = path.startsWith('/') ? path : `/${path}`
  return `${base}${p}`
}

/** Build an Auth API path: /v1/auth + /login → /v1/auth/login */
export function authPath(path = ''): string {
  const base = config.api.authPath
  if (!path) return base
  const p = path.startsWith('/') ? path : `/${path}`
  return `${base}${p}`
}

/** Axios baseURL — gateway root, or direct storage host when override is set. */
export function getAxiosBaseUrl(): string {
  if (config.api.directStorageUrl) {
    return config.api.directStorageUrl
  }
  return config.api.baseUrl
}
