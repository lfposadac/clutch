import { createContext, useCallback, useContext, useState, type ReactNode } from 'react'
import { es, type MessageKey } from './es'
import { en } from './en'
import { currentLang, saveLang, type Lang } from './lang'

const dict = { es, en }

type Ctx = { lang: Lang; t: (k: MessageKey) => string; setLang: (l: Lang) => void }
const I18n = createContext<Ctx | null>(null)

export function I18nProvider({ children }: { children: ReactNode }) {
  const [lang, setState] = useState<Lang>(currentLang)
  const setLang = useCallback((l: Lang) => {
    saveLang(l)
    setState(l)
  }, [])
  const t = useCallback((k: MessageKey) => dict[lang][k], [lang])
  return <I18n.Provider value={{ lang, t, setLang }}>{children}</I18n.Provider>
}

export function useI18n() {
  const c = useContext(I18n)
  if (!c) throw new Error('useI18n fuera de I18nProvider')
  return c
}
