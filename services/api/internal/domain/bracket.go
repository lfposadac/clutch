package domain

import (
	"errors"
	"fmt"
	"time"
)

type MatchStatus string

const (
	MatchPending   MatchStatus = "pending"   // falta al menos un participante
	MatchReady     MatchStatus = "ready"     // los dos listos para jugar
	MatchReported  MatchStatus = "reported"  // uno reportó; falta el otro
	MatchDisputed  MatchStatus = "disputed"  // los reportes no coinciden: decide la organización
	MatchCompleted MatchStatus = "completed" // con resultado (o avance por bye)
	MatchVoid      MatchStatus = "void"      // no existe en la práctica (bye contra bye)
)

const MaxScore = 999

type Score struct {
	A int `json:"score_a"`
	B int `json:"score_b"`
}

type MatchSlot struct {
	UserID string // vacío mientras no se conoce
	Handle string
	Empty  bool // nunca se va a llenar
}

type MatchLink struct {
	Code string
	Slot int
}

// Match es una partida tal como la guarda la API. Code es el ID del motor
// (W1-1, L2-3, GF, R1-2); los enlaces usan códigos.
type Match struct {
	ID, Code, Stage   string
	Round, Position   int
	Bye, Void         bool
	Slots             [2]MatchSlot
	WinnerTo, LoserTo *MatchLink
	Status            MatchStatus
	Score             *Score
	WinnerID          string
	Reports           [2]*Score
	// Resolución de la organización: quién fijó el resultado y cuándo. Vacío
	// si el resultado salió de los reportes de los jugadores.
	ResolvedBy, ResolvedByHandle string
	ResolvedAt                   *time.Time
	Dirty                        bool // cambió y hay que guardarlo
}

// Bracket es el agregado de las partidas de un torneo: todas las reglas de
// avance viven aquí y no tocan la base de datos.
type Bracket struct {
	Format  Format
	Matches []*Match // en orden de juego
	byCode  map[string]*Match
	Events  []Event
}

// Event es algo que pasó y que se publicará (webhooks).
type Event struct {
	Type    string // match.completed
	MatchID string
}

var (
	ErrNotParticipant = &RuleError{"solo los jugadores de la partida reportan su resultado"}
	errUnknownLink    = errors.New("enlace a una partida inexistente")
)

// NewBracket arma el agregado y resuelve lo que ya se puede resolver (byes).
func NewBracket(format Format, matches []*Match) (*Bracket, error) {
	b := &Bracket{Format: format, Matches: matches, byCode: make(map[string]*Match, len(matches))}
	for _, m := range matches {
		b.byCode[m.Code] = m
	}
	for _, m := range matches {
		for _, l := range []*MatchLink{m.WinnerTo, m.LoserTo} {
			if l != nil && (b.byCode[l.Code] == nil || l.Slot < 0 || l.Slot > 1) {
				return nil, fmt.Errorf("%s → %s: %w", m.Code, l.Code, errUnknownLink)
			}
		}
	}
	for _, m := range matches {
		b.refresh(m)
	}
	return b, nil
}

func (b *Bracket) set(m *Match, s MatchStatus) {
	if m.Status != s {
		m.Status, m.Dirty = s, true
	}
}

// refresh recalcula el estado de una partida que todavía no termina. Un bye
// con su jugador conocido se completa solo y lo hace avanzar.
func (b *Bracket) refresh(m *Match) {
	if m.Status == MatchCompleted {
		return
	}
	switch {
	case m.Void:
		b.set(m, MatchVoid)
	case m.Bye:
		live := m.Slots[0]
		if live.Empty {
			live = m.Slots[1]
		}
		if live.UserID != "" {
			b.finish(m, nil, live.UserID, "")
		} else {
			b.set(m, MatchPending)
		}
	case m.Slots[0].UserID != "" && m.Slots[1].UserID != "":
		if m.Status == "" || m.Status == MatchPending {
			b.set(m, MatchReady)
		}
	default:
		b.set(m, MatchPending)
	}
}

func (b *Bracket) place(l *MatchLink, userID string) {
	if l == nil || userID == "" {
		return
	}
	t := b.byCode[l.Code]
	if t.Slots[l.Slot].UserID == userID {
		return
	}
	t.Slots[l.Slot].UserID, t.Dirty = userID, true
	b.refresh(t)
}

func (b *Bracket) finish(m *Match, s *Score, winner, loser string) {
	m.Score, m.WinnerID, m.Dirty = s, winner, true
	b.set(m, MatchCompleted)
	b.Events = append(b.Events, Event{Type: "match.completed", MatchID: m.ID})
	b.place(m.WinnerTo, winner)
	b.place(m.LoserTo, loser)
}

func (b *Bracket) validate(s Score) error {
	if s.A < 0 || s.B < 0 || s.A > MaxScore || s.B > MaxScore {
		return &ValidationError{"score", "marcador fuera de rango"}
	}
	if s.A == s.B && b.Format != RoundRobin {
		return &ValidationError{"score", "en eliminación no hay empates"}
	}
	return nil
}

func (b *Bracket) decide(m *Match, s Score) {
	switch {
	case s.A > s.B:
		b.finish(m, &s, m.Slots[0].UserID, m.Slots[1].UserID)
	case s.B > s.A:
		b.finish(m, &s, m.Slots[1].UserID, m.Slots[0].UserID)
	default: // empate de liga: no hay a dónde avanzar
		b.finish(m, &s, "", "")
	}
}

func playable(m *Match) error {
	switch m.Status {
	case MatchReady, MatchReported, MatchDisputed:
		return nil
	case MatchCompleted:
		return &RuleError{"la partida ya tiene resultado"}
	default:
		return &RuleError{"la partida todavía no tiene a sus dos jugadores"}
	}
}

// Report registra el marcador que da un jugador (cupo 0 = A). Si coincide con
// el del rival, la partida termina; si no, queda en disputa.
func (b *Bracket) Report(m *Match, userID string, s Score) error {
	if err := playable(m); err != nil {
		return err
	}
	if m.Status == MatchDisputed {
		return &RuleError{"la partida está en disputa: decide la organización"}
	}
	me := -1
	for i, sl := range m.Slots {
		if sl.UserID == userID {
			me = i
		}
	}
	if me < 0 {
		return ErrNotParticipant
	}
	if err := b.validate(s); err != nil {
		return err
	}
	m.Reports[me], m.Dirty = &s, true
	other := m.Reports[1-me]
	switch {
	case other == nil:
		b.set(m, MatchReported)
	case *other == s:
		b.decide(m, s)
	default:
		b.set(m, MatchDisputed)
	}
	return nil
}

// Resolve: la organización fija el resultado (disputas, o cuando un jugador no
// reporta). Queda registrado quién lo hizo y cuándo.
func (b *Bracket) Resolve(m *Match, s Score, by string, at time.Time) error {
	if err := playable(m); err != nil {
		return err
	}
	if err := b.validate(s); err != nil {
		return err
	}
	m.ResolvedBy, m.ResolvedAt = by, &at
	b.decide(m, s)
	return nil
}

// Done: todas las partidas que existen tienen resultado.
func (b *Bracket) Done() bool {
	for _, m := range b.Matches {
		if m.Status != MatchCompleted && m.Status != MatchVoid {
			return false
		}
	}
	return true
}

// Champion: el ganador de la última partida de una eliminación.
func (b *Bracket) Champion() string {
	if b.Format == RoundRobin || len(b.Matches) == 0 || !b.Done() {
		return ""
	}
	return b.Matches[len(b.Matches)-1].WinnerID
}

// CanStart: arrancar exige el check-in abierto y suficientes jugadores confirmados.
func CanStart(t Tournament, checkedIn int) error {
	if t.Status != StatusCheckIn {
		return &RuleError{"el torneo arranca desde el check-in"}
	}
	min := 2
	if t.Format == DoubleElimination {
		min = 3
	}
	if checkedIn < min {
		return &RuleError{fmt.Sprintf("se necesitan al menos %d jugadores con check-in (hay %d)", min, checkedIn)}
	}
	return nil
}

// StandingRow es una fila de la tabla de una liga.
type StandingRow struct {
	Rank         int    `json:"rank"`
	UserID       string `json:"user_id"`
	Handle       string `json:"handle"`
	Played       int    `json:"played"`
	Wins         int    `json:"wins"`
	Draws        int    `json:"draws"`
	Losses       int    `json:"losses"`
	Points       int    `json:"points"`
	ScoreFor     int    `json:"score_for"`
	ScoreAgainst int    `json:"score_against"`
	ScoreDiff    int    `json:"score_diff"`
}
