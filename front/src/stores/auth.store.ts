import { create } from 'zustand'
import { persist, createJSONStorage, type StateStorage } from 'zustand/middleware'
import type { UserProfile } from '@/types/common'

/**
 * Custom state storage that dynamically selects localStorage or sessionStorage
 * based on the rememberMe flag stored in localStorage.
 */
const dynamicStorage: StateStorage = {
  getItem: (name: string) => {
    try {
      // Always try localStorage first (for persist rehydration)
      const ls = window.localStorage.getItem(name)
      if (ls) return ls
      // Fall back to sessionStorage
      return window.sessionStorage.getItem(name)
    } catch {
      return null
    }
  },
  setItem: (name: string, value: string) => {
    try {
      const rememberMe = window.localStorage.getItem('rememberMe') !== 'false'
      if (rememberMe) {
        window.localStorage.setItem(name, value)
        window.sessionStorage.removeItem(name) // Clear stale data from other storage
      } else {
        window.sessionStorage.setItem(name, value)
        window.localStorage.removeItem(name) // Clear stale data from other storage
      }
    } catch {
      // Storage full or unavailable - ignore
    }
  },
  removeItem: (name: string) => {
    try {
      window.localStorage.removeItem(name)
      window.sessionStorage.removeItem(name)
    } catch {
      // Ignore
    }
  },
}

interface AuthState {
  // State
  accessToken: string | null
  refreshToken: string | null
  user: UserProfile | null
  isAuthenticated: boolean
  rememberMe: boolean

  // Actions
  setAuth: (accessToken: string, refreshToken: string, user: UserProfile, rememberMe?: boolean) => void
  clearAuth: () => void
  setUser: (user: UserProfile) => void
  restoreAuth: () => void
  setRememberMe: (remember: boolean) => void
}

/**
 * Auth store with persistence.
 * Manages authentication state across the application.
 * Tokens are persisted to localStorage or sessionStorage based on rememberMe.
 */
export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      accessToken: null,
      refreshToken: null,
      user: null,
      isAuthenticated: false,
      rememberMe: true,

      setAuth: (accessToken, refreshToken, user, rememberMe?: boolean) => {
        const rm = rememberMe ?? get().rememberMe
        if (typeof window !== 'undefined') {
          const storage = rm ? window.localStorage : window.sessionStorage
          storage.setItem('accessToken', accessToken)
          storage.setItem('refreshToken', refreshToken)
          window.localStorage.setItem('rememberMe', String(rm))
        }
        set({
          accessToken,
          refreshToken,
          user,
          isAuthenticated: true,
          rememberMe: rm,
        })
      },

      clearAuth: () => {
        if (typeof window !== 'undefined') {
          window.localStorage.removeItem('accessToken')
          window.localStorage.removeItem('refreshToken')
          window.sessionStorage.removeItem('accessToken')
          window.sessionStorage.removeItem('refreshToken')
        }
        set({
          accessToken: null,
          refreshToken: null,
          user: null,
          isAuthenticated: false,
        })
      },

      setUser: (user: UserProfile) => {
        set({ user })
      },

      restoreAuth: () => {
        if (typeof window === 'undefined') return
        try {
          // Try localStorage first, then sessionStorage
          const accessToken =
            window.localStorage.getItem('accessToken') ??
            window.sessionStorage.getItem('accessToken')
          const refreshToken =
            window.localStorage.getItem('refreshToken') ??
            window.sessionStorage.getItem('refreshToken')

          if (accessToken && refreshToken) {
            set({ accessToken, refreshToken, isAuthenticated: true })
          } else {
            set({ accessToken: null, refreshToken: null, isAuthenticated: false })
          }
        } catch {
          // Storage unavailable
        }
      },

      setRememberMe: (remember: boolean) => {
        if (typeof window !== 'undefined') {
          window.localStorage.setItem('rememberMe', String(remember))
        }
        set({ rememberMe: remember })
      },
    }),
    {
      name: 'auth-storage',
      storage: createJSONStorage(() => dynamicStorage),
      partialize: (state) => ({
        accessToken: state.accessToken,
        refreshToken: state.refreshToken,
        user: state.user,
        isAuthenticated: state.isAuthenticated,
        rememberMe: state.rememberMe,
      }),
    }
  )
)
