import { lazy, Suspense } from 'react'
import { BrowserRouter, HashRouter, Navigate, Route, Routes } from 'react-router'
import { useSignedIn } from './api/useSession'
import { Layout } from './components/Layout'
import { Loading } from './components/ui'
import { useI18n } from './i18n'

const AuthPage = lazy(() => import('./features/auth/AuthPage'))
const OrgsPage = lazy(() => import('./features/orgs/OrgsPage'))
const OrgPage = lazy(() => import('./features/orgs/OrgPage'))
const WebhooksPage = lazy(() => import('./features/webhooks/WebhooksPage'))
const TournamentPage = lazy(() => import('./features/tournaments/TournamentPage'))

function Private() {
  return useSignedIn() ? <Layout /> : <Navigate to="/login" replace />
}

function NotFound() {
  const { t } = useI18n()
  return <p className="empty">{t('common.notFound')}</p>
}

// La demo vive en una carpeta de GitHub Pages, que no reescribe rutas: ahí
// las rutas van después de #.
const Router = import.meta.env.VITE_DEMO === 'true' ? HashRouter : BrowserRouter

export default function App() {
  return (
    <Router>
      <Suspense fallback={<Loading />}>
        <Routes>
          <Route path="/login" element={<AuthPage mode="login" />} />
          <Route path="/register" element={<AuthPage mode="register" />} />
          <Route element={<Private />}>
            <Route index element={<Navigate to="/orgs" replace />} />
            <Route path="/orgs" element={<OrgsPage />} />
            <Route path="/orgs/:org" element={<OrgPage />} />
            <Route path="/orgs/:org/webhooks" element={<WebhooksPage />} />
            <Route path="/tournaments/:id" element={<TournamentPage />} />
            <Route path="*" element={<NotFound />} />
          </Route>
        </Routes>
      </Suspense>
    </Router>
  )
}
