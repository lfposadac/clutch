// Datos ficticios de la demo: una liga amateur de Medellín con torneos en
// varios estados, para recorrer todo sin crear nada. Alias y correos inventados.
import type { DemoApi, Store, Tournament, User } from './server'
import { DEMO_EMAIL, DEMO_PASSWORD } from './server'

const HANDLES = [
  'nova_cali', 'ParceroAim', 'kRaken.mde', 'luzbel', 'tinto_frio', 'zorro_andino', 'mamba_co', 'pixelmona',
  'bichota.gg', 'arepa_rush', 'condor77', 'la_chilindrina', 'cafeconleche', 'Tormenta', 'quinchia', 'monte_azul',
]

const day = 86_400_000
const at = (days: number, hour = 19) => {
  const d = new Date(Date.now() + days * day)
  d.setUTCHours(hour + 5, 0, 0, 0) // hora de Colombia
  return d.toISOString()
}

export function seed(db: Store, api: DemoApi) {
  const now = new Date().toISOString()
  // Los jugadores no tienen contraseña conocida: solo la cuenta demo entra.
  const user = (email: string, handle: string, password: string = crypto.randomUUID()): User => {
    const u = { id: db.id(), email, handle, password, created_at: now }
    db.users.push(u)
    return u
  }
  const demo = user(DEMO_EMAIL, 'demo_org', DEMO_PASSWORD)
  const players = HANDLES.map((h) => user(`${h.replace(/[^a-z0-9]/gi, '').toLowerCase()}@jugadores.example`, h))

  const liga = { id: db.id(), name: 'Liga Andina', slug: 'liga-andina', created_at: now, members: { [demo.id]: 'owner' as const } }
  const caribe = { id: db.id(), name: 'Copa Caribe', slug: 'copa-caribe', created_at: now, members: { [demo.id]: 'staff' as const } }
  db.orgs.push(liga, caribe)
  db.webhooks.push({
    id: db.id(),
    org_id: liga.id,
    url: 'https://bot.liga-andina.example/clutch',
    events: ['match.completed', 'tournament.completed'],
    created_at: at(-12),
  })

  const tournament = (org: string, t: Omit<Tournament, 'id' | 'org_id' | 'created_at' | 'rules'> & { rules?: string }, playerCount: number, checkedIn = 0) => {
    const full: Tournament = { rules: '', ...t, id: db.id(), org_id: org, created_at: now }
    db.tournaments.push(full)
    db.registrations.set(
      full.id,
      players.slice(0, playerCount).map((p, i) => ({ user_id: p.id, checked_in: i < checkedIn, registered_at: at(-10 + i / 10) })),
    )
    return full
  }

  // En juego: eliminación sencilla con la primera ronda jugada y una disputa.
  const valorant = tournament(
    liga.id,
    {
      name: 'Copa Valorant Medellín',
      game: 'valorant',
      format: 'single_elimination',
      status: 'check_in',
      region: 'co',
      max_players: 8,
      starts_at: at(-1),
      rules: 'Mejor de 3 mapas. Reporten el marcador apenas termine la partida; si no coinciden, decide la organización.',
    },
    8,
    8,
  )
  api.start(valorant, false)
  const vb = db.brackets.get(valorant.id)!.bracket
  for (const m of vb.matches.filter((x) => x.round === 1)) api.resolve(m.id, { score_a: 2, score_b: m.position % 2 }, demo.id)
  const [semi1, semi2] = vb.matches.filter((x) => x.round === 2)
  // Una semifinal con los dos reportes de acuerdo; la otra, en disputa.
  api.report(semi2!.id, semi2!.slots[0].userId, { score_a: 2, score_b: 0 })
  api.report(semi2!.id, semi2!.slots[1].userId, { score_a: 2, score_b: 0 })
  api.report(semi1!.id, semi1!.slots[0].userId, { score_a: 2, score_b: 1 })
  api.report(semi1!.id, semi1!.slots[1].userId, { score_a: 1, score_b: 2 })

  // En juego: liga con la mitad de las fechas jugadas.
  const fc = tournament(
    liga.id,
    { name: 'Liga EA FC Bogotá', game: 'ea_sports_fc', format: 'round_robin', status: 'check_in', region: 'co', max_players: 6, starts_at: at(-7) },
    6,
    6,
  )
  api.start(fc, false)
  const fb = db.brackets.get(fc.id)!.bracket
  const scores = [
    [3, 1], [2, 2], [0, 1], [4, 2], [1, 1], [2, 0], [1, 3], [2, 1],
  ]
  fb.matches.slice(0, scores.length).forEach((m, i) => api.resolve(m.id, { score_a: scores[i]![0]!, score_b: scores[i]![1]! }, demo.id))

  // Check-in abierto: se puede arrancar desde la demo (el motor arma el bracket).
  tournament(
    liga.id,
    { name: 'Rocket League LATAM Open', game: 'rocket_league', format: 'double_elimination', status: 'check_in', region: 'latam', max_players: 16, starts_at: at(1) },
    7,
    6,
  )

  // Inscripciones abiertas y un borrador.
  tournament(caribe.id, { name: 'Street Fighter 6 Barranquilla', game: 'street_fighter_6', format: 'single_elimination', status: 'registration', region: 'co', max_players: 16, starts_at: at(9) }, 5)
  tournament(liga.id, { name: 'Free Fire Copa Paisa', game: 'free_fire', format: 'single_elimination', status: 'draft', region: 'co', max_players: 32, starts_at: at(21) }, 0)

  // Terminado.
  const cs = tournament(
    liga.id,
    { name: 'CS2 Duelos de Navidad', game: 'counter_strike_2', format: 'single_elimination', status: 'check_in', region: 'latam', max_players: 4, starts_at: at(-20) },
    4,
    4,
  )
  api.start(cs, false)
  const cb = db.brackets.get(cs.id)!.bracket
  for (const m of [...cb.matches]) if (m.status === 'ready') api.resolve(m.id, { score_a: 16, score_b: 12 }, demo.id)
  for (const m of [...cb.matches]) if (m.status === 'ready') api.resolve(m.id, { score_a: 13, score_b: 16 }, demo.id)
}
