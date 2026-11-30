import { createContext, useContext } from 'react'
import { DEFAULT_LANG, translate } from './translations'

export const I18nContext = createContext({
  lang: DEFAULT_LANG,
  setLang: () => {},
  toggleLang: () => {},
  t: (key, vars) => translate(DEFAULT_LANG, key, vars),
})

export function useI18n() {
  return useContext(I18nContext)
}
