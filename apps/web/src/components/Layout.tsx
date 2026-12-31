import { Suspense } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router'
import { useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import { clearSession, refreshToken } from '../api/session'
import { useI18n } from '../i18n'
import { Loading } from './ui'

export function Layout() {
  const { t, lang, setLang } = useI18n()
  const qc = useQueryClient()
  const navigate = useNavigate()

  async function logout() {
    const token = refreshToken()
    if (token) await api.POST('/v1/auth/logout', { body: { refresh_token: token } }).catch(() => undefined)
    clearSession()
    qc.clear()
    navigate('/login')
  }

  return (
    <div className="shell">
      <a className="skip" href="#main">
        {t('nav.skip')}
      </a>
      <header className="topbar">
        <NavLink to="/orgs" className="brand">
          CLUTCH
        </NavLink>
        <nav aria-label={t('nav.main')}>
          <NavLink to="/orgs">{t('nav.orgs')}</NavLink>
        </nav>
        <div className="topbar-actions">
          <button type="button" className="btn btn-ghost" onClick={() => setLang(lang === 'es' ? 'en' : 'es')}>
            {t('nav.lang')}
          </button>
          <button type="button" className="btn btn-ghost" onClick={logout}>
            {t('nav.logout')}
          </button>
        </div>
      </header>
      {import.meta.env.VITE_DEMO === 'true' && (
        <p className="demo-banner">
          {t('demo.banner')} <a href={`${import.meta.env.BASE_URL}app/`}>{t('demo.playerApp')}</a>
        </p>
      )}
      <main id="main" tabIndex={-1}>
        <Suspense fallback={<Loading />}>
          <Outlet />
        </Suspense>
      </main>
    </div>
  )
}
