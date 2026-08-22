import { create } from 'zustand'
import { persist, createJSONStorage } from 'zustand/middleware'
import { config } from '@/config'

interface UIState {
  language: 'fa' | 'en'
  setLanguage: (lang: 'fa' | 'en') => void
}

/**
 * UI store with persistence.
 * Manages global UI preferences including language.
 * Persisted in localStorage under key `ui-storage`.
 */
export const useUIStore = create<UIState>()(
  persist(
    (set) => ({
      language: config.defaultLanguage,

      setLanguage: (lang: 'fa' | 'en') => {
        set({ language: lang })
      },
    }),
    {
      name: 'ui-storage',
      storage: createJSONStorage(() => {
        if (typeof window === 'undefined') return localStorage
        return window.localStorage
      }),
    }
  )
)
