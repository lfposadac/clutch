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

/**
 * Identidad visual de cada juego en las tarjetas: una sigla y un color de
 * acento. No se usan logos ni arte de los juegos (son marcas de terceros).
 */
export const GAME_ART: Record<Game, { abbr: string; color: string }> = {
  valorant: { abbr: 'VAL', color: '#ff4655' },
  league_of_legends: { abbr: 'LOL', color: '#c8a24a' },
  counter_strike_2: { abbr: 'CS2', color: '#e8a33d' },
  dota_2: { abbr: 'DOTA', color: '#d0402f' },
  free_fire: { abbr: 'FF', color: '#ffb703' },
  fortnite: { abbr: 'FN', color: '#a35bd6' },
  ea_sports_fc: { abbr: 'FC', color: '#1ed66f' },
  rocket_league: { abbr: 'RL', color: '#2f9bff' },
  street_fighter_6: { abbr: 'SF6', color: '#ff3fa4' },
  other: { abbr: 'GG', color: '#7c8bb3' },
}
