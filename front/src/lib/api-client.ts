/**
 * Axios singleton + interceptors for the Storage Frontend.
 *
 * - base URL from env (Gateway-first)
 * - Authorization, X-Tenant-Id, X-Application-Code
 * - X-Language, Accept-Language
 * - X-Request-Id, X-Correlation-Id
 * - Idempotency-Key on mutating methods
 * - multipart FormData (boundary handled by browser/axios)
 * - blob downloads
 * - structured error parsing
 * - strips internal file fields; normalises backend DTOs
 */

import axios, {
  AxiosError,
  type AxiosInstance,
  type AxiosResponse,
  type InternalAxiosRequestConfig,
} from 'axios'
import { v4 as uuidv4 } from 'uuid'
import { config, getAxiosBaseUrl, authPath } from '@/config'
import {
  getAcceptLanguageHeader,
  getLanguageHeader,
  resolveLanguage,
} from '@/shared/i18n/language'
import { sanitiseFilePayload } from '@/lib/file-mapper'

export interface ApiError {
  message: string
  code?: string
  status?: number
  details?: Record<string, unknown>
}

export interface ApiResponse<T> {
  data: T
  message?: string
  success: boolean
}

// ─── Pluggable getters ────────────────────────────────────────────────────────

let _getAuthToken: () => string | null = () => null
let _getActiveTenantId: () => string | null = () => null
let _getLanguage: () => 'fa' | 'en' = resolveLanguage

export function setTokenGetter(fn: () => string | null) {
  _getAuthToken = fn
}
export function setTenantIdGetter(fn: () => string | null) {
  _getActiveTenantId = fn
}
export function setLanguageGetter(fn: () => 'fa' | 'en') {
  _getLanguage = fn
}

// ─── Token helpers ────────────────────────────────────────────────────────────

function getAccessToken(): string | null {
  const injected = _getAuthToken()
  if (injected !== null) return injected
  if (typeof window === 'undefined') return null
  return (
    window.localStorage.getItem('accessToken') ||
    window.sessionStorage.getItem('accessToken')
  )
}

function getRefreshToken(): string | null {
  if (typeof window === 'undefined') return null
  return (
    window.localStorage.getItem('refreshToken') ||
    window.sessionStorage.getItem('refreshToken')
  )
}

function setTokens(accessToken: string, refreshToken: string) {
  if (typeof window === 'undefined') return
  const rememberMe = window.localStorage.getItem('rememberMe') !== 'false'
  const storage = rememberMe ? window.localStorage : window.sessionStorage
  storage.setItem('accessToken', accessToken)
  storage.setItem('refreshToken', refreshToken)
}

function clearTokens() {
  if (typeof window === 'undefined') return
  ;['accessToken', 'refreshToken', 'auth-storage'].forEach((key) => {
    window.localStorage.removeItem(key)
    window.sessionStorage.removeItem(key)
  })
}

// ─── Refresh queue ────────────────────────────────────────────────────────────

let isRefreshing = false
let failedQueue: Array<{
  resolve: (token: string) => void
  reject: (error: unknown) => void
}> = []

function processQueue(error: unknown, token: string | null) {
  failedQueue.forEach((prom) => {
    if (error || !token) {
      prom.reject(error)
    } else {
      prom.resolve(token)
    }
  })
  failedQueue = []
}

const MUTATING_METHODS = new Set(['post', 'put', 'patch', 'delete'])

// ─── Envelope unwrap (go-common uses `result`; some services use `data`) ───────

export function unwrapEnvelope<T>(body: unknown): T {
  if (body && typeof body === 'object') {
    const obj = body as Record<string, unknown>
    if ('result' in obj && obj.result !== undefined) {
      return obj.result as T
    }
    if ('data' in obj && obj.data !== undefined && !('page' in obj) && !('total' in obj)) {
      // Prefer nested data only when it looks like an envelope, not a paginated payload
      // that already has data+total at top level after unwrap.
      return obj.data as T
    }
  }
  return body as T
}

function parseErrorBody(data: unknown): Partial<ApiError> {
  if (!data || typeof data !== 'object') return {}
  const d = data as Record<string, unknown>
  // Nested error object: { error: { code, message } } or { error: "string" }
  if (d.error && typeof d.error === 'object') {
    const err = d.error as Record<string, unknown>
    return {
      message: String(err.message ?? d.message ?? 'An error occurred'),
      code: err.code != null ? String(err.code) : undefined,
      details: (err.details as Record<string, unknown>) ?? (d.details as Record<string, unknown>),
    }
  }
  if (typeof d.error === 'string') {
    return { message: d.error, code: d.code != null ? String(d.code) : undefined }
  }
  return {
    message: d.message != null ? String(d.message) : undefined,
    code: d.code != null ? String(d.code) : undefined,
    details: d.details as Record<string, unknown> | undefined,
  }
}

// ─── Factory ──────────────────────────────────────────────────────────────────

function createApiClient(): AxiosInstance {
  const client = axios.create({
    baseURL: getAxiosBaseUrl(),
    timeout: config.api.timeout,
    headers: {
      'Content-Type': 'application/json',
    },
    withCredentials: false,
  })

  client.interceptors.request.use(
    (requestConfig: InternalAxiosRequestConfig) => {
      // Authorization
      const token = getAccessToken()
      if (token && requestConfig.headers) {
        requestConfig.headers.Authorization = `Bearer ${token}`
      }

      // Language
      const lang = _getLanguage()
      if (requestConfig.headers) {
        requestConfig.headers['X-Language'] = getLanguageHeader(lang)
        requestConfig.headers['Accept-Language'] = getAcceptLanguageHeader(lang)
      }

      // Application code
      if (requestConfig.headers) {
        requestConfig.headers['X-Application-Code'] = config.app.code
      }

      // Tenant ID
      let tenantId = _getActiveTenantId()
      if (!tenantId) {
        try {
          // eslint-disable-next-line @typescript-eslint/no-require-imports
          const { useTenantStore } = require('@/stores/tenant.store')
          tenantId = useTenantStore.getState().activeTenantId
        } catch {
          // SSR / tests
        }
      }
      if (tenantId && requestConfig.headers) {
        requestConfig.headers['X-Tenant-Id'] = tenantId
      }

      // Tracing
      if (requestConfig.headers) {
        requestConfig.headers['X-Request-Id'] = uuidv4()
        requestConfig.headers['X-Correlation-Id'] = uuidv4()
      }

      // Idempotency-Key for mutations (do not overwrite if caller set one)
      const method = (requestConfig.method || '').toLowerCase()
      if (MUTATING_METHODS.has(method) && requestConfig.headers) {
        const existing =
          requestConfig.headers['Idempotency-Key'] ??
          requestConfig.headers['idempotency-key']
        if (!existing) {
          requestConfig.headers['Idempotency-Key'] = uuidv4()
        }
      }

      // FormData: let the runtime set multipart boundary
      if (typeof FormData !== 'undefined' && requestConfig.data instanceof FormData) {
        if (requestConfig.headers) {
          delete requestConfig.headers['Content-Type']
          // axios v1 may use AxiosHeaders
          if (typeof requestConfig.headers.set === 'function') {
            requestConfig.headers.set('Content-Type', undefined as unknown as string)
            requestConfig.headers.delete?.('Content-Type')
          }
        }
      }

      return requestConfig
    },
    (error: AxiosError) => Promise.reject(error)
  )

  client.interceptors.response.use(
    (response: AxiosResponse) => {
      // Skip sanitising binary responses
      if (response.config.responseType === 'blob' || response.data instanceof Blob) {
        return response
      }
      if (response.data && typeof response.data === 'object') {
        const body = response.data as Record<string, unknown>
        if ('result' in body) {
          body.result = sanitiseFilePayload(body.result)
        }
        if ('data' in body) {
          body.data = sanitiseFilePayload(body.data)
        }
      }
      return response
    },
    async (error: AxiosError) => {
      const originalRequest = error.config as InternalAxiosRequestConfig & {
        _retry?: boolean
      }

      const url = originalRequest?.url || ''
      const isAuthEndpoint =
        url.includes('/auth/login') ||
        url.includes('/auth/register') ||
        url.includes('/auth/refresh') ||
        url.includes('/auth/otp')

      if (error.response?.status === 403) {
        try {
          const { toast } = await import('sonner')
          toast.error('Permission denied')
        } catch {
          // ignore
        }
        const parsed = parseErrorBody(error.response?.data)
        const apiError: ApiError = {
          message: parsed.message || 'Permission denied',
          code: parsed.code || 'storage_access_denied',
          status: 403,
          details: parsed.details,
        }
        return Promise.reject(apiError)
      }

      if (error.response?.status === 401 && originalRequest && !isAuthEndpoint) {
        if (originalRequest._retry) {
          clearTokens()
          if (typeof window !== 'undefined') {
            window.location.href = '/login'
          }
          return Promise.reject(error)
        }

        if (isRefreshing) {
          return new Promise<string>((resolve, reject) => {
            failedQueue.push({ resolve, reject })
          })
            .then((token) => {
              if (originalRequest.headers) {
                originalRequest.headers.Authorization = `Bearer ${token}`
              }
              return client(originalRequest)
            })
            .catch((err) => Promise.reject(err))
        }

        originalRequest._retry = true
        isRefreshing = true

        const refreshToken = getRefreshToken()
        if (!refreshToken) {
          isRefreshing = false
          clearTokens()
          if (typeof window !== 'undefined') {
            window.location.href = '/login'
          }
          return Promise.reject(error)
        }

        try {
          // Refresh via Gateway auth path (not hardcoded backend)
          const response = await axios.post(
            `${getAxiosBaseUrl()}${authPath('/refresh')}`,
            { refreshToken },
            { headers: { 'Content-Type': 'application/json' } }
          )

          const body = response.data?.data ?? response.data?.result ?? response.data
          const accessToken = body.accessToken ?? body.access_token
          const newRefreshToken =
            body.refreshToken ?? body.refresh_token ?? refreshToken

          setTokens(accessToken, newRefreshToken)
          processQueue(null, accessToken)

          if (originalRequest.headers) {
            originalRequest.headers.Authorization = `Bearer ${accessToken}`
          }
          return client(originalRequest)
        } catch (refreshError) {
          processQueue(refreshError, null)
          clearTokens()
          if (typeof window !== 'undefined') {
            window.location.href = '/login'
          }
          return Promise.reject(refreshError)
        } finally {
          isRefreshing = false
        }
      }

      const parsed = parseErrorBody(error.response?.data)
      const apiError: ApiError = {
        message:
          parsed.message ||
          error.message ||
          'An error occurred',
        code: parsed.code || error.code,
        status: error.response?.status,
        details: parsed.details,
      }

      // Never log tokens/secrets
      return Promise.reject(apiError)
    }
  )

  return client
}

/** Singleton API client — routes through Gateway by default. */
export const apiClient = createApiClient()

// ─── HTTP method helpers ──────────────────────────────────────────────────────

export const api = {
  get: <T>(url: string, params?: Record<string, unknown>, axiosConfig?: object) =>
    apiClient
      .get(url, { params, ...axiosConfig })
      .then((res) => unwrapEnvelope<T>(res.data)),

  post: <T>(url: string, data?: unknown, axiosConfig?: object) =>
    apiClient.post(url, data, axiosConfig).then((res) => unwrapEnvelope<T>(res.data)),

  put: <T>(url: string, data?: unknown, axiosConfig?: object) =>
    apiClient.put(url, data, axiosConfig).then((res) => unwrapEnvelope<T>(res.data)),

  patch: <T>(url: string, data?: unknown, axiosConfig?: object) =>
    apiClient.patch(url, data, axiosConfig).then((res) => unwrapEnvelope<T>(res.data)),

  delete: <T>(url: string, axiosConfig?: object) =>
    apiClient.delete(url, axiosConfig).then((res) => unwrapEnvelope<T>(res.data)),
}
