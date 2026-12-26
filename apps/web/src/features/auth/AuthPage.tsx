import { useState, type FormEvent } from 'react'
import { Link, Navigate, useNavigate } from 'react-router'
import { useMutation } from '@tanstack/react-query'
import { api } from '../../api/client'
import { setSession } from '../../api/session'
import { unwrap } from '../../api/unwrap'
import { useSignedIn } from '../../api/useSession'
import { ErrorNote, Field, fieldError } from '../../components/ui'
import { useI18n } from '../../i18n'

export default function AuthPage({ mode }: { mode: 'login' | 'register' }) {
  const { t } = useI18n()
  const navigate = useNavigate()
  const signedIn = useSignedIn()
  const demo = import.meta.env.VITE_DEMO === 'true' && mode === 'login'
  const [form, setForm] = useState(
    demo ? { email: 'demo@clutch.dev', password: 'demo-clutch-2026', handle: '' } : { email: '', password: '', handle: '' },
  )

  const submit = useMutation({
    mutationFn: () =>
      mode === 'login'
        ? unwrap(api.POST('/v1/auth/login', { body: { email: form.email, password: form.password } }))
        : unwrap(api.POST('/v1/auth/register', { body: form })),
    onSuccess: (s) => {
      setSession(s)
      navigate('/orgs', { replace: true })
    },
  })

  if (signedIn && !submit.isPending) return <Navigate to="/orgs" replace />

  const onSubmit = (e: FormEvent) => {
    e.preventDefault()
    submit.mutate()
  }
  const set = (k: keyof typeof form) => (e: { target: { value: string } }) => setForm({ ...form, [k]: e.target.value })
  const title = mode === 'login' ? t('auth.login') : t('auth.register')

  return (
    <main className="auth" id="main">
      <section className="auth-card">
        <p className="brand">CLUTCH</p>
        <p className="muted">{t('app.tagline')}</p>
        <h1>{title}</h1>
        {demo && <p className="demo-note">{t('demo.login')}</p>}
        <form onSubmit={onSubmit} noValidate>
          <Field label={t('auth.email')} type="email" autoComplete="email" required value={form.email}
            onChange={set('email')} error={fieldError(submit.error, 'email')} />
          {mode === 'register' && (
            <Field label={t('auth.handle')} autoComplete="username" required value={form.handle} onChange={set('handle')}
              hint={t('auth.handleHint')} error={fieldError(submit.error, 'handle')} />
          )}
          <Field label={t('auth.password')} type="password" required
            autoComplete={mode === 'login' ? 'current-password' : 'new-password'} value={form.password}
            onChange={set('password')} hint={mode === 'register' ? t('auth.passwordHint') : undefined}
            error={fieldError(submit.error, 'password')} />
          {submit.error && !Object.keys(fieldErrorMap(submit.error)).length && <ErrorNote error={submit.error} />}
          <button className="btn btn-primary" type="submit" disabled={submit.isPending}>
            {title}
          </button>
        </form>
        <p className="muted">
          {mode === 'login' ? t('auth.noAccount') : t('auth.haveAccount')}{' '}
          <Link to={mode === 'login' ? '/register' : '/login'}>{mode === 'login' ? t('auth.register') : t('auth.login')}</Link>
        </p>
      </section>
    </main>
  )
}

function fieldErrorMap(error: unknown): Record<string, string> {
  return error && typeof error === 'object' && 'fields' in error ? (error.fields as Record<string, string>) : {}
}
