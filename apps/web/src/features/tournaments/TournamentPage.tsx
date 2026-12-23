import { useParams } from 'react-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api/client'
import { unwrap } from '../../api/unwrap'
import type { TournamentStatus } from '../../api/types'
import { ErrorNote, Loading, PageHead } from '../../components/ui'
import { useI18n } from '../../i18n'
import type { MessageKey } from '../../i18n/es'
import { orgTournamentsKey } from '../orgs/OrgPage'
import { formatDate, gameName } from './labels'
import { StatusTag } from './StatusTag'

export const tournamentKey = (id: string) => ['tournaments', id] as const

// Transiciones manuales que permite la API (domain.CanTransition).
const MOVES: Partial<Record<TournamentStatus, { to: TournamentStatus; label: MessageKey }[]>> = {
  draft: [{ to: 'registration', label: 't.open' }],
  registration: [{ to: 'check_in', label: 't.openCheckIn' }],
  check_in: [{ to: 'registration', label: 't.backToRegistration' }],
}
const CANCELLABLE: TournamentStatus[] = ['draft', 'registration', 'check_in']

export default function TournamentPage() {
  const { id = '' } = useParams()
  const { t, lang } = useI18n()
  const qc = useQueryClient()
  const path = { params: { path: { id } } }
  const tournament = useQuery({ queryKey: tournamentKey(id), queryFn: () => unwrap(api.GET('/v1/tournaments/{id}', path)) })
  const regs = useQuery({
    queryKey: [...tournamentKey(id), 'registrations'],
    queryFn: () => unwrap(api.GET('/v1/tournaments/{id}/registrations', path)),
  })
  const refresh = async () => {
    await qc.invalidateQueries({ queryKey: tournamentKey(id) })
    if (tournament.data) await qc.invalidateQueries({ queryKey: orgTournamentsKey(tournament.data.org_id) })
  }
  const move = useMutation({
    mutationFn: (status: TournamentStatus) => unwrap(api.POST('/v1/tournaments/{id}/status', { ...path, body: { status } })),
    onSuccess: refresh,
  })
  const start = useMutation({ mutationFn: () => unwrap(api.POST('/v1/tournaments/{id}/start', path)), onSuccess: refresh })
  const kick = useMutation({
    mutationFn: (user: string) => unwrap(api.DELETE('/v1/tournaments/{id}/registrations/{user}', { params: { path: { id, user } } })),
    onSuccess: refresh,
  })

  if (tournament.isPending) return <Loading />
  if (tournament.error) return <ErrorNote error={tournament.error} onRetry={() => tournament.refetch()} />
  const tour = tournament.data
  const busy = move.isPending || start.isPending
  const editableRoster = CANCELLABLE.includes(tour.status)

  return (
    <>
      <PageHead title={tour.name}>
        <StatusTag status={tour.status} />
      </PageHead>
      <dl className="facts">
        <div><dt>{t('t.game')}</dt><dd>{gameName(tour.game, t)}</dd></div>
        <div><dt>{t('t.format')}</dt><dd>{t(`format.${tour.format}`)}</dd></div>
        <div><dt>{t('t.region')}</dt><dd>{t(`region.${tour.region as 'co'}`)}</dd></div>
        <div><dt>{t('t.startsAt')}</dt><dd>{formatDate(tour.starts_at, lang)}</dd></div>
        <div><dt>{t('t.registrations')}</dt><dd>{tour.registered}/{tour.max_players}</dd></div>
      </dl>

      {(MOVES[tour.status] || CANCELLABLE.includes(tour.status)) && (
        <section className="panel" aria-labelledby="actions">
          <h2 id="actions">{t('t.actions')}</h2>
          {tour.status === 'check_in' && <p className="muted">{t('t.startHint')}</p>}
          <div className="actions start">
            {tour.status === 'check_in' && (
              <button type="button" className="btn btn-primary" disabled={busy} onClick={() => start.mutate()}>
                {t('t.start')}
              </button>
            )}
            {MOVES[tour.status]?.map((m) => (
              <button key={m.to} type="button" className={tour.status === 'check_in' ? 'btn' : 'btn btn-primary'} disabled={busy}
                onClick={() => move.mutate(m.to)}>
                {t(m.label)}
              </button>
            ))}
            {CANCELLABLE.includes(tour.status) && (
              <button type="button" className="btn btn-danger" disabled={busy}
                onClick={() => window.confirm(t('t.confirmCancel')) && move.mutate('cancelled')}>
                {t('t.cancel')}
              </button>
            )}
          </div>
          {(move.error || start.error) && <ErrorNote error={move.error ?? start.error} />}
        </section>
      )}

      <section aria-labelledby="regs">
        <h2 id="regs" className="section-title">{t('t.registrations')}</h2>
        {regs.isPending ? (
          <Loading />
        ) : regs.error ? (
          <ErrorNote error={regs.error} onRetry={() => regs.refetch()} />
        ) : regs.data.length === 0 ? (
          <p className="empty">{t('t.noRegistrations')}</p>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th scope="col">{t('auth.handle')}</th>
                <th scope="col">{t('t.checkedIn')}</th>
                {editableRoster && <th scope="col"><span className="sr-only">{t('t.actions')}</span></th>}
              </tr>
            </thead>
            <tbody>
              {regs.data.map((r) => (
                <tr key={r.user_id}>
                  <td>{r.handle}</td>
                  <td>{r.checked_in ? '✓' : '—'}</td>
                  {editableRoster && (
                    <td className="right">
                      <button type="button" className="btn btn-ghost" disabled={kick.isPending}
                        aria-label={`${t('t.remove')} ${r.handle}`}
                        onClick={() => window.confirm(t('t.confirmRemove')) && kick.mutate(r.user_id)}>
                        {t('t.remove')}
                      </button>
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        )}
        {kick.error && <ErrorNote error={kick.error} />}
      </section>
    </>
  )
}
