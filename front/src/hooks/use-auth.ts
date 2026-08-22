'use client'

import { useAuthStore } from '@/stores/auth.store'

export function useAuth() {
  const { accessToken, refreshToken, user, isAuthenticated, rememberMe, setAuth, clearAuth, setUser, restoreAuth, setRememberMe } = useAuthStore()
  return { accessToken, refreshToken, user, isAuthenticated, rememberMe, setAuth, clearAuth, setUser, restoreAuth, setRememberMe }
}
