export interface TenantSummary {
  id: string
  name: string
  slug?: string
}

export interface UserProfile {
  id: string
  email: string
  name: string
  avatar_url?: string
  tenants?: TenantSummary[]
}

export interface ApiError {
  code: string
  message: string
  status?: number
  details?: Record<string, unknown>
}

export interface ApiResponse<T> {
  success: boolean
  data: T
  message?: string
}

export interface PaginatedResponse<T> {
  data: T[]
  meta: {
    page: number
    page_size: number
    total: number
    total_pages: number
  }
  success: boolean
}
