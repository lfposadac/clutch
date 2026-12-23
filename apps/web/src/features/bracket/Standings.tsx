import type { StandingRow } from '../../api/types'
import { useI18n } from '../../i18n'

export function Standings({ rows }: { rows: StandingRow[] }) {
  const { t } = useI18n()
  const cols = [['played', 's.played'], ['wins', 's.wins'], ['draws', 's.draws'], ['losses', 's.losses'], ['score_diff', 's.diff'], ['points', 's.points']] as const
  return (
    <table className="table standings">
      <caption className="sr-only">{t('b.standings')}</caption>
      <thead>
        <tr>
          <th scope="col">#</th>
          <th scope="col">{t('s.player')}</th>
          {cols.map(([, label]) => <th key={label} scope="col" className="num">{t(label)}</th>)}
        </tr>
      </thead>
      <tbody>
        {rows.map((r) => (
          <tr key={r.user_id}>
            <td>{r.rank}</td>
            <th scope="row">{r.handle}</th>
            {cols.map(([k]) => <td key={k} className="num">{k === 'score_diff' && r[k] > 0 ? `+${r[k]}` : r[k]}</td>)}
          </tr>
        ))}
      </tbody>
    </table>
  )
}
