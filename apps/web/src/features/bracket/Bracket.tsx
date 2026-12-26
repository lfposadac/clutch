import { useState, type FormEvent } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api/client'
import { unwrap } from '../../api/unwrap'
import type { Match } from '../../api/types'
import { ErrorNote } from '../../components/ui'
import { useI18n } from '../../i18n'
import { group } from './group'

const RESOLVABLE: Match['status'][] = ['ready', 'reported', 'disputed']

export function Bracket({ matches, tournamentId, canResolve }: { matches: Match[]; tournamentId: string; canResolve: boolean }) {
  const { t } = useI18n()
  return (
    <div className="bracket">
      {group(matches).map((section) => (
        <section key={section.stage} aria-labelledby={`stage-${section.stage}`}>
          <h3 id={`stage-${section.stage}`} className="stage-title">{t(`b.stage.${section.stage}`)}</h3>
          <div className="rounds">
            {section.columns.map((col) => (
              <ol key={col.round} className="round" aria-label={`${t('b.round')} ${col.round}`}>
                <li className="round-title" aria-hidden="true">{t('b.round')} {col.round}</li>
                {col.matches.map((m) => (
                  <li key={m.id}>
                    <MatchCard match={m} tournamentId={tournamentId} canResolve={canResolve} />
                  </li>
                ))}
              </ol>
            ))}
          </div>
        </section>
      ))}
    </div>
  )
}

export function MatchCard({ match, tournamentId, canResolve }: { match: Match; tournamentId: string; canResolve: boolean }) {
  const { t, lang } = useI18n()
  const [open, setOpen] = useState(false)
  const name = (i: 0 | 1) => {
    const p = match.players[i]
    return p?.handle ?? (p?.empty ? t('b.bye') : t('b.tbd'))
  }
  const score = (i: 0 | 1) => (match.score ? (i === 0 ? match.score.score_a : match.score.score_b) : '')
  const won = (i: 0 | 1) => match.winner_id !== undefined && match.players[i]?.user_id === match.winner_id

  return (
    <article className={`match match-${match.status}`} aria-label={`${match.code}: ${name(0)} vs ${name(1)}`}>
      <header>
        <span className="code">{match.code}</span>
        <span className="match-status">{t(`m.status.${match.status}`)}</span>
      </header>
      {([0, 1] as const).map((i) => (
        <div key={i} className={`slot${won(i) ? ' won' : ''}`}>
          <span>{name(i)}</span>
          <span className="score">
            {match.reported[i] && !match.score ? <span className="sr-only">{t('b.reported')}</span> : null}
            {match.reported[i] && !match.score ? '•' : score(i)}
          </span>
        </div>
      ))}
      {match.resolution && (
        <p className="resolution">
          {t('b.resolvedBy')} {match.resolution.handle ?? '—'} ·{' '}
          {new Date(match.resolution.at).toLocaleString(lang === 'es' ? 'es-CO' : 'en', { dateStyle: 'short', timeStyle: 'short' })}
        </p>
      )}
      {canResolve && RESOLVABLE.includes(match.status) && (
        open ? (
          <ResolveForm match={match} tournamentId={tournamentId} names={[name(0), name(1)]} onDone={() => setOpen(false)} />
        ) : (
          <button type="button" className="btn btn-ghost btn-small" onClick={() => setOpen(true)}>
            {t('b.resolve')}
          </button>
        )
      )}
    </article>
  )
}

function ResolveForm({ match, tournamentId, names, onDone }: { match: Match; tournamentId: string; names: [string, string]; onDone: () => void }) {
  const { t } = useI18n()
  const qc = useQueryClient()
  const [a, setA] = useState('')
  const [b, setB] = useState('')
  const resolve = useMutation({
    mutationFn: () =>
      unwrap(api.POST('/v1/matches/{id}/resolve', { params: { path: { id: match.id } }, body: { score_a: Number(a), score_b: Number(b) } })),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ['tournaments', tournamentId] })
      onDone()
    },
  })
  const submit = (e: FormEvent) => {
    e.preventDefault()
    resolve.mutate()
  }
  return (
    <form className="resolve" onSubmit={submit}>
      <p className="muted">{t('b.resolveHint')}</p>
      <div className="resolve-scores">
        <label>
          <span>{names[0]}</span>
          <input type="number" min={0} max={999} required value={a} onChange={(e) => setA(e.target.value)} />
        </label>
        <label>
          <span>{names[1]}</span>
          <input type="number" min={0} max={999} required value={b} onChange={(e) => setB(e.target.value)} />
        </label>
      </div>
      {resolve.error && <ErrorNote error={resolve.error} />}
      <div className="actions">
        <button type="button" className="btn btn-small" onClick={onDone}>{t('common.cancel')}</button>
        <button type="submit" className="btn btn-primary btn-small" disabled={resolve.isPending}>{t('b.save')}</button>
      </div>
    </form>
  )
}
