import { useState, type FormEvent } from 'react'
import type { TournamentInput } from '../../api/types'
import { ErrorNote, Field, fieldError, SelectField, TextArea } from '../../components/ui'
import { useI18n } from '../../i18n'
import { FORMATS, fromLocalInput, gameName, GAMES, REGIONS, toLocalInput } from './labels'

type Props = { onSubmit: (input: TournamentInput) => void; pending: boolean; error: unknown; onCancel: () => void }

export function TournamentForm({ onSubmit, pending, error, onCancel }: Props) {
  const { t } = useI18n()
  const [f, setF] = useState(() => {
    // Por defecto: dentro de una semana a las 7 p. m.
    const nextWeek = new Date(Date.now() + 7 * 24 * 3600_000)
    nextWeek.setHours(19, 0, 0, 0)
    return { name: '', game: 'valorant', format: 'single_elimination', region: 'co', max_players: '16',
      starts_at: toLocalInput(nextWeek), rules: '' }
  })
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value })
  const err = (k: string) => fieldError(error, k)

  function submit(e: FormEvent) {
    e.preventDefault()
    onSubmit({ ...f, max_players: Number(f.max_players), starts_at: fromLocalInput(f.starts_at) } as TournamentInput)
  }

  return (
    <form className="panel form-grid" onSubmit={submit}>
      <h2>{t('org.newTournament')}</h2>
      <Field label={t('t.name')} value={f.name} onChange={set('name')} required minLength={3} maxLength={80} error={err('name')} />
      <SelectField label={t('t.game')} value={f.game} onChange={set('game')} error={err('game')}
        options={GAMES.map((g) => ({ value: g, label: gameName(g, t) }))} />
      <SelectField label={t('t.format')} value={f.format} onChange={set('format')} error={err('format')}
        options={FORMATS.map((v) => ({ value: v, label: t(`format.${v}`) }))} />
      <SelectField label={t('t.region')} value={f.region} onChange={set('region')} error={err('region')}
        options={REGIONS.map((r) => ({ value: r, label: t(`region.${r}`) }))} />
      <Field label={t('t.maxPlayers')} type="number" min={2} max={256} value={f.max_players} onChange={set('max_players')}
        hint={t('t.maxPlayersHint')} error={err('max_players')} />
      <Field label={t('t.startsAt')} type="datetime-local" value={f.starts_at} onChange={set('starts_at')} required error={err('starts_at')} />
      <div className="span-2">
        <TextArea label={t('t.rules')} rows={4} maxLength={5000} value={f.rules} onChange={set('rules')} error={err('rules')} />
      </div>
      {error && Object.keys((error as { fields?: object }).fields ?? {}).length === 0 ? (
        <div className="span-2">
          <ErrorNote error={error} />
        </div>
      ) : null}
      <div className="span-2 actions">
        <button type="button" className="btn" onClick={onCancel}>
          {t('common.cancel')}
        </button>
        <button type="submit" className="btn btn-primary" disabled={pending}>
          {t('t.create')}
        </button>
      </div>
    </form>
  )
}
