import { api } from '@/api/base'
import { authPath } from '@/config'
import type { UserProfile, TenantSummary } from '@/types/common'

// ── Auth response types ───────────────────────────────────────────────────────

interface LoginResponse {
  accessToken: string
  refreshToken: string
  user: UserProfile
}

interface OtpRequestResponse {
  message?: string
}

// ── Auth API service (via Gateway) ────────────────────────────────────────────

export const authApi = {
  /**
   * Authenticate with email and password.
   */
  login: (email: string, password: string): Promise<LoginResponse> =>
    api.post<LoginResponse>(authPath('/login'), { email, password }),

  /**
   * Request a one-time password (Auth backend: POST /otp/send).
   */
  requestOtp: (email: string): Promise<OtpRequestResponse> =>
    api.post<OtpRequestResponse>(authPath('/otp/send'), {
      email,
      type: 'login',
    }),

  /**
   * Verify an OTP code.
   */
  verifyOtp: (email: string, code: string): Promise<LoginResponse> =>
    api.post<LoginResponse>(authPath('/otp/verify'), {
      email,
      code,
      type: 'login',
    }),

  /**
   * Fetch the current user's profile and associated tenants.
   */
  getUserInfo: (): Promise<UserProfile & { tenants: TenantSummary[] }> =>
    api.get<UserProfile & { tenants: TenantSummary[] }>(authPath('/userinfo')),

  /**
   * Invalidate the current session on the server.
   */
  logout: (): Promise<void> => api.post<void>(authPath('/logout')),
}
