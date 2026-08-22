'use client'

import { createContext, useContext, useCallback, type ReactNode } from 'react'
import { useUIStore } from '@/stores/ui.store'
import { t as translateFn, type TranslationKey } from './translations'

type Lang = 'fa' | 'en'

interface LanguageContextValue {
  lang: Lang
  setLang: (lang: Lang) => void
  toggleLanguage: () => void
  t: (key: TranslationKey) => string
}

const LanguageContext = createContext<LanguageContextValue>({
  lang: 'fa',
  setLang: () => {},
  toggleLanguage: () => {},
  t: (key) => key,
})

/**
 * Language provider that reads language from the ui store.
 * Children re-render automatically when the language changes
 * because the store subscription drives the context value.
 */
export function LanguageProvider({ children }: { children: ReactNode }) {
  const language = useUIStore((state) => state.language)
  const setLanguage = useUIStore((state) => state.setLanguage)

  const setLang = useCallback(
    (lang: Lang) => {
      setLanguage(lang)
    },
    [setLanguage]
  )

  const toggleLanguage = useCallback(() => {
    setLanguage(language === 'fa' ? 'en' : 'fa')
  }, [language, setLanguage])

  const t = useCallback(
    (key: TranslationKey) => translateFn(key, language),
    [language]
  )

  return (
    <LanguageContext.Provider value={{ lang: language, setLang, toggleLanguage, t }}>
      {children}
    </LanguageContext.Provider>
  )
}

export function useLanguage() {
  return useContext(LanguageContext)
}

/** @deprecated Use useLanguage() instead */
export function useLang() {
  const { lang, setLang, toggleLanguage } = useLanguage()
  return { lang, setLang, toggleLanguage }
}

/** @deprecated Use useLanguage() instead */
export function useT() {
  const { t, lang } = useLanguage()
  return { t, lang }
}
