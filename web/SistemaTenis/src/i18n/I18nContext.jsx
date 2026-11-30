import { useCallback, useEffect, useMemo, useState } from 'react'
import { I18nContext } from './useI18n'
import {
  DEFAULT_LANG,
  LANG_STORAGE_KEY,
  normalizeLang,
  translate,
} from './translations'

function readInitialLang() {
  try {
    const saved = window.localStorage.getItem(LANG_STORAGE_KEY)
    if (saved) return normalizeLang(saved)
  } catch {
    // ignore storage failures
  }
  return DEFAULT_LANG
}

export function I18nProvider({ children }) {
  const [lang, setLangState] = useState(readInitialLang)

  useEffect(() => {
    try {
      window.localStorage.setItem(LANG_STORAGE_KEY, lang)
    } catch {
      // ignore storage failures
    }
    if (typeof document !== 'undefined') {
      document.documentElement.lang = lang === 'en' ? 'en' : 'pt-BR'
    }
  }, [lang])

  const setLang = useCallback((next) => {
    setLangState(normalizeLang(next))
  }, [])

  const toggleLang = useCallback(() => {
    setLangState((prev) => (prev === 'pt' ? 'en' : 'pt'))
  }, [])

  const t = useCallback((key, vars) => translate(lang, key, vars), [lang])

  const value = useMemo(
    () => ({ lang, setLang, toggleLang, t }),
    [lang, setLang, toggleLang, t],
  )

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>
}
