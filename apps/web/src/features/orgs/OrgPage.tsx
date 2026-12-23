import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api/client'
import { unwrap } from '../../api/unwrap'
import type { TournamentInput } from '../../api/types'
import { ErrorNote, Loading, PageHead } from '../../components/ui'
import { useI18n } from '../../i18n'
import { formatDate, gameName } from '../tournaments/labels'
import { StatusTag } from '../tournaments/StatusTag'
import { TournamentForm } from '../tournaments/TournamentForm'
import { orgsKey } from './OrgsPage'

export const orgTournamentsKey = (org: string) => ['orgs', org, 'tournaments'] as const

export default function OrgPage() {
  const { org = '' } = useParams()
  const { t, lang } = useI18n()
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [creating, setCreating] = useState(false)
  const orgs = useQuery({ queryKey: orgsKey, queryFn: () => unwrap(api.GET('/v1/orgs')) })
  const tournaments = useQuery({
    queryKey: orgTournamentsKey(org),
    queryFn: () => unwrap(api.GET('/v1/orgs/{org}/tournaments', { params: { path: { org } } })),
  })
  const create = useMutation({
    mutationFn: (body: TournamentInput) => unwrap(api.POST('/v1/orgs/{org}/tournaments', { params: { path: { org } }, body })),
    onSuccess: async (tour) => {
      await qc.invalidateQueries({ queryKey: orgTournamentsKey(org) })
      navigate(`/tournaments/${tour.id}`)
    },
  })
  const current = orgs.data?.find((o) => o.id === org)

  return (
    <>
      <PageHead title={current?.name ?? t('org.tournaments')}>
        {(current?.role === 'owner' || current?.role === 'admin') && (
          <Link className="btn" to={`/orgs/${org}/webhooks`}>
            {t('wh.title')}
          </Link>
        )}
        {!creating && (
          <button type="button" className="btn btn-primary" onClick={() => setCreating(true)}>
            {t('org.newTournament')}
          </button>
        )}
      </PageHead>
      {creating && (
        <TournamentForm pending={create.isPending} error={create.error} onSubmit={(b) => create.mutate(b)}
          onCancel={() => {
            create.reset()
            setCreating(false)
          }} />
      )}
      <h2 className="section-title">{t('org.tournaments')}</h2>
      {tournaments.isPending ? (
        <Loading />
      ) : tournaments.error ? (
        <ErrorNote error={tournaments.error} onRetry={() => tournaments.refetch()} />
      ) : tournaments.data.length === 0 ? (
        <p className="empty">{t('org.empty')}</p>
      ) : (
        <ul className="cards">
          {tournaments.data.map((tour) => (
            <li key={tour.id} className="card">
              <Link to={`/tournaments/${tour.id}`}>
                <h3>{tour.name}</h3>
              </Link>
              <p className="muted">
                {gameName(tour.game, t)} · {t(`format.${tour.format}`)}
              </p>
              <p className="muted">
                {formatDate(tour.starts_at, lang)} · {tour.registered}/{tour.max_players} {t('t.players')}
              </p>
              <StatusTag status={tour.status} />
            </li>
          ))}
        </ul>
      )}
    </>
  )
}
