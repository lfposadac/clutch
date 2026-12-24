import type { Game } from '../api/types'
import { GAME_ART } from '../features/tournaments/labels'

/**
 * Franja del juego en tarjetas y en la portada del torneo: la sigla en grande
 * sobre el color del juego. Decorativa: el nombre del juego va en texto aparte.
 * El color llega como atributo de SVG (la CSP no admite estilos en línea).
 */
export function GameBanner({ game, size = 'card' }: { game: Game; size?: 'card' | 'hero' }) {
  const art = GAME_ART[game]
  return (
    <svg className={`game-banner game-banner-${size}`} viewBox="0 0 400 120" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
      <defs>
        <linearGradient id={`g-${game}-${size}`} x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor={art.color} stopOpacity="0.95" />
          <stop offset="1" stopColor="#0a0e1a" stopOpacity="1" />
        </linearGradient>
        <pattern id={`p-${game}-${size}`} width="14" height="14" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
          <rect width="2" height="14" fill="#ffffff" fillOpacity="0.07" />
        </pattern>
      </defs>
      <rect width="400" height="120" fill={`url(#g-${game}-${size})`} />
      <rect width="400" height="120" fill={`url(#p-${game}-${size})`} />
      <text x="388" y={size === 'hero' ? 88 : 112} textAnchor="end" className="game-abbr">
        {art.abbr}
      </text>
    </svg>
  )
}
