import { lazy, Suspense } from 'react'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router'
import { useSignedIn } from './api/useSession'
import { Layout } from './components/Layout'
import { Loading } from './components/ui'
import { useI18n } from './i18n'

const AuthPage = lazy(() => import('./features/auth/AuthPage'))
const OrgsPage = lazy(() => import('./features/orgs/OrgsPage'))

function Private() {
  return useSignedIn() ? <Layout /> : <Navigate to="/login" replace />
}

function NotFound() {
  const { t } = useI18n()
  return <p className="empty">{t('common.notFound')}</p>
}

export default function App() {
  return (
    <BrowserRouter>
      <Suspense fallback={<Loading />}>
        <Routes>
          <Route path="/login" element={<AuthPage mode="login" />} />
          <Route path="/register" element={<AuthPage mode="register" />} />
          <Route element={<Private />}>
            <Route index element={<Navigate to="/orgs" replace />} />
            <Route path="/orgs" element={<OrgsPage />} />
            <Route path="*" element={<NotFound />} />
          </Route>
        </Routes>
      </Suspense>
    </BrowserRouter>
  )
}
