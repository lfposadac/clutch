export type Lang = 'es' | 'en'

// Preferencia de idioma: lo único que la web guarda además de la sesión.
const KEY = 'clutch.lang'

export function currentLang(): Lang {
  const saved = sessionStorage.getItem(KEY)
  if (saved === 'es' || saved === 'en') return saved
  return navigator.language.toLowerCase().startsWith('es') ? 'es' : 'en'
}

export function saveLang(l: Lang) {
  sessionStorage.setItem(KEY, l)
  document.documentElement.lang = l
}
