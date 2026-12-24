import { useParams } from 'react-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api/client'
import { unwrap } from '../../api/unwrap'
import type { TournamentStatus } from '../../api/types'
import { ErrorNote, Loading } from '../../components/ui'
import { useI18n } from '../../i18n'
import type { MessageKey } from '../../i18n/es'
import { orgTournamentsKey } from '../orgs/OrgPage'
import { formatDate, gameName } from './labels'
import { GameBanner } from '../../components/GameBanner'
import { StatusTag } from './StatusTag'
import { Bracket, MatchCard } from '../bracket/Bracket'
import { champion } from '../bracket/group'
import { Standings } from '../bracket/Standings'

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
  const playing = tournament.data?.status === 'in_progress'
  const started = playing || tournament.data?.status === 'completed'
  // Mientras se juega, el bracket se refresca solo cada 10 s.
  const matches = useQuery({
    queryKey: [...tournamentKey(id), 'matches'],
    queryFn: () => unwrap(api.GET('/v1/tournaments/{id}/matches', path)),
    enabled: started,
    refetchInterval: playing ? 10_000 : false,
  })
  const standings = useQuery({
    queryKey: [...tournamentKey(id), 'standings'],
    queryFn: () => unwrap(api.GET('/v1/tournaments/{id}/standings', path)),
    enabled: started && tournament.data?.format === 'round_robin',
    refetchInterval: playing ? 10_000 : false,
  })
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
      <header className="hero">
        <GameBanner game={tour.game} size="hero" />
        <div className="hero-body">
          <p className="game-name">{gameName(tour.game, t)}</p>
          <h1>{tour.name}</h1>
          <StatusTag status={tour.status} />
        </div>
      </header>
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

      {started && (
        <>
          {matches.data && champion(matches.data) && (
            <p className="champion">
              <span>{t('b.champion')}</span> {champion(matches.data)?.handle}
            </p>
          )}
          {playing && matches.data && (
            <section className="panel" aria-labelledby="disputes">
              <h2 id="disputes">{t('b.disputes')}</h2>
              {matches.data.filter((m) => m.status === 'disputed').length === 0 ? (
                <p className="muted">{t('b.noDisputes')}</p>
              ) : (
                <div className="dispute-list">
                  {matches.data.filter((m) => m.status === 'disputed').map((m) => (
                    <MatchCard key={m.id} match={m} tournamentId={id} canResolve />
                  ))}
                </div>
              )}
            </section>
          )}
          {standings.data && standings.data.length > 0 && (
            <section aria-labelledby="standings">
              <h2 id="standings" className="section-title">{t('b.standings')}</h2>
              <Standings rows={standings.data} />
            </section>
          )}
          <section aria-labelledby="bracket">
            <h2 id="bracket" className="section-title">{t(tour.format === 'round_robin' ? 'b.matches' : 'b.title')}</h2>
            {matches.isPending ? (
              <Loading />
            ) : matches.error ? (
              <ErrorNote error={matches.error} onRetry={() => matches.refetch()} />
            ) : (
              <Bracket matches={matches.data} tournamentId={id} canResolve={playing} />
            )}
          </section>
        </>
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
