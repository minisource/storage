import { config } from '@/config'

export function resolveLanguage(): 'fa' | 'en' {
  if (typeof window === 'undefined') return config.defaultLanguage
  try {
    const ui = JSON.parse(window.localStorage.getItem('ui-storage') ?? '{}')
    const lang = ui?.state?.language
    if (lang === 'fa' || lang === 'en') return lang
  } catch {
    // ignore
  }
  return config.defaultLanguage
}

export function getLanguageHeader(lang: 'fa' | 'en'): string {
  return lang
}

export function getAcceptLanguageHeader(lang: 'fa' | 'en'): string {
  return lang === 'fa' ? 'fa-IR,fa;q=0.9,en;q=0.8' : 'en-US,en;q=0.9'
}
