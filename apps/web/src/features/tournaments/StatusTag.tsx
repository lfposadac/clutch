import type { TournamentStatus } from '../../api/types'
import { useI18n } from '../../i18n'

export function StatusTag({ status }: { status: TournamentStatus }) {
  const { t } = useI18n()
  return <span className={`tag status-${status}`}>{t(`status.${status}`)}</span>
}
