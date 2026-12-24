import { useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api/client'
import { unwrap } from '../../api/unwrap'
import type { EventType } from '../../api/types'
import { ErrorNote, Field, fieldError, Loading, PageHead } from '../../components/ui'
import { useI18n } from '../../i18n'
import { orgsKey } from '../orgs/OrgsPage'
import { formatDate } from '../tournaments/labels'

const EVENTS: EventType[] = ['tournament.started', 'match.completed', 'tournament.completed']
const key = (org: string) => ['orgs', org, 'webhooks'] as const

export default function WebhooksPage() {
  const { org = '' } = useParams()
  const { t } = useI18n()
  const qc = useQueryClient()
  const orgs = useQuery({ queryKey: orgsKey, queryFn: () => unwrap(api.GET('/v1/orgs')) })
  const role = orgs.data?.find((o) => o.id === org)?.role
  const admin = role === 'owner' || role === 'admin'
  const hooks = useQuery({
    queryKey: key(org),
    queryFn: () => unwrap(api.GET('/v1/orgs/{org}/webhooks', { params: { path: { org } } })),
    enabled: admin,
  })
  const [url, setUrl] = useState('')
  const [events, setEvents] = useState<EventType[]>(EVENTS)
  const [secret, setSecret] = useState<string | null>(null)
  const [copied, setCopied] = useState(false)
  const create = useMutation({
    mutationFn: () => unwrap(api.POST('/v1/orgs/{org}/webhooks', { params: { path: { org } }, body: { url, events } })),
    onSuccess: (h) => {
      setSecret(h.secret)
      setUrl('')
      return qc.invalidateQueries({ queryKey: key(org) })
    },
  })
  const remove = useMutation({
    mutationFn: (webhook: string) => unwrap(api.DELETE('/v1/orgs/{org}/webhooks/{webhook}', { params: { path: { org, webhook } } })),
    onSuccess: () => qc.invalidateQueries({ queryKey: key(org) }),
  })
  const toggle = (e: EventType) => setEvents(events.includes(e) ? events.filter((x) => x !== e) : [...events, e])
  const submit = (e: FormEvent) => {
    e.preventDefault()
    create.mutate()
  }
  async function copy() {
    if (!secret) return
    await navigator.clipboard.writeText(secret)
    setCopied(true)
  }

  const title = (
    <PageHead title={t('wh.title')}>
      <Link to={`/orgs/${org}`}>{orgs.data?.find((o) => o.id === org)?.name}</Link>
    </PageHead>
  )
  if (orgs.isPending) return <Loading />
  if (!admin) return <>{title}<p className="empty">{t('wh.adminOnly')}</p></>

  return (
    <>
      {title}
      <p className="muted lead">{t('wh.intro')}</p>

      {secret ? (
        <section className="panel secret" aria-labelledby="secret" role="alert">
          <h2 id="secret">{t('wh.secretTitle')}</h2>
          <p className="muted">{t('wh.secretHint')}</p>
          <code className="secret-value">{secret}</code>
          <div className="actions start">
            <button type="button" className="btn" onClick={copy}>{copied ? t('wh.copied') : t('wh.copy')}</button>
            <button type="button" className="btn btn-primary" onClick={() => { setSecret(null); setCopied(false) }}>{t('wh.done')}</button>
          </div>
        </section>
      ) : (
        <form className="panel" onSubmit={submit}>
          <h2>{t('wh.add')}</h2>
          <Field label={t('wh.url')} type="url" inputMode="url" required placeholder="https://" value={url}
            onChange={(e) => setUrl(e.target.value)} error={fieldError(create.error, 'url')} />
          <fieldset className="checks">
            <legend>{t('wh.events')}</legend>
            {EVENTS.map((e) => (
              <label key={e}>
                <input type="checkbox" checked={events.includes(e)} onChange={() => toggle(e)} /> {t(`event.${e}`)}
                <code>{e}</code>
              </label>
            ))}
            {fieldError(create.error, 'events') && <small className="field-error">{fieldError(create.error, 'events')}</small>}
          </fieldset>
          {create.error && !fieldError(create.error, 'url') && !fieldError(create.error, 'events') && <ErrorNote error={create.error} />}
          <div className="actions">
            <button type="submit" className="btn btn-primary" disabled={create.isPending || events.length === 0}>{t('wh.add')}</button>
          </div>
        </form>
      )}

      {hooks.isPending ? (
        <Loading />
      ) : hooks.error ? (
        <ErrorNote error={hooks.error} onRetry={() => hooks.refetch()} />
      ) : hooks.data.length === 0 ? (
        <p className="empty">{t('wh.empty')}</p>
      ) : (
        <ul className="hooks">
          {hooks.data.map((h) => (
            <li key={h.id} className="panel">
              <div className="hook-head">
                <code className="hook-url">{h.url}</code>
                <button type="button" className="btn btn-danger btn-small" disabled={remove.isPending}
                  aria-label={`${t('wh.delete')} ${h.url}`}
                  onClick={() => window.confirm(t('wh.confirmDelete')) && remove.mutate(h.id)}>
                  {t('wh.delete')}
                </button>
              </div>
              <p className="muted">{h.events.map((e) => t(`event.${e}`)).join(' · ')}</p>
              <Deliveries org={org} webhook={h.id} />
            </li>
          ))}
        </ul>
      )}
      {remove.error && <ErrorNote error={remove.error} />}
    </>
  )
}

function Deliveries({ org, webhook }: { org: string; webhook: string }) {
  const { t, lang } = useI18n()
  const [open, setOpen] = useState(false)
  const q = useQuery({
    queryKey: [...key(org), webhook, 'deliveries'],
    queryFn: () => unwrap(api.GET('/v1/orgs/{org}/webhooks/{webhook}/deliveries', { params: { path: { org, webhook } } })),
    enabled: open,
    refetchInterval: open ? 10_000 : false,
  })
  return (
    <div>
      <button type="button" className="btn btn-ghost btn-small" aria-expanded={open} onClick={() => setOpen(!open)}>
        {open ? t('wh.hide') : t('wh.deliveries')}
      </button>
      {open && (q.isPending ? <Loading /> : q.error ? <ErrorNote error={q.error} /> : q.data.length === 0 ? (
        <p className="muted">{t('wh.noDeliveries')}</p>
      ) : (
        <table className="table">
          <thead>
            <tr>
              <th scope="col">{t('wh.events')}</th>
              <th scope="col">{t('wh.when')}</th>
              <th scope="col">{t('wh.attempts')}</th>
              <th scope="col">{t('wh.lastStatus')}</th>
            </tr>
          </thead>
          <tbody>
            {q.data.map((d) => (
              <tr key={d.id}>
                <td>{t(`event.${d.event_type}`)}</td>
                <td>{formatDate(d.created_at, lang)}</td>
                <td className="num">{d.attempts}</td>
                <td>
                  <span className={`tag delivery-${d.status}`}>{t(`wh.status.${d.status}`)}</span>{' '}
                  {d.last_status ?? ''} {d.last_error && <span className="muted">{d.last_error}</span>}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      ))}
    </div>
  )
}
