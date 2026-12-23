import type { Game } from '../../api/types'
import type { MessageKey } from '../../i18n/es'

// Los juegos son marcas: se escriben igual en todos los idiomas, salvo "otro".
const GAME_NAMES: Record<Exclude<Game, 'other'>, string> = {
  valorant: 'VALORANT',
  league_of_legends: 'League of Legends',
  counter_strike_2: 'Counter-Strike 2',
  dota_2: 'Dota 2',
  free_fire: 'Free Fire',
  fortnite: 'Fortnite',
  ea_sports_fc: 'EA SPORTS FC',
  rocket_league: 'Rocket League',
  street_fighter_6: 'Street Fighter 6',
}

export const GAMES = [...(Object.keys(GAME_NAMES) as Game[]), 'other'] as Game[]
export const FORMATS = ['single_elimination', 'double_elimination', 'round_robin'] as const
export const REGIONS = ['latam', 'co', 'mx', 'ar', 'cl', 'pe', 'ec', 've', 'uy', 'py', 'bo', 'cr', 'pa', 'gt', 'do', 'br'] as const

export const gameName = (g: Game, t: (k: MessageKey) => string) => (g === 'other' ? t('game.other') : GAME_NAMES[g])

export function formatDate(iso: string, lang: string) {
  return new Intl.DateTimeFormat(lang === 'es' ? 'es-CO' : 'en-US', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(iso))
}

// <input type="datetime-local"> trabaja en hora local sin zona; la API, en ISO 8601.
export const toLocalInput = (d: Date) => new Date(d.getTime() - d.getTimezoneOffset() * 60_000).toISOString().slice(0, 16)
export const fromLocalInput = (v: string) => new Date(v).toISOString()
