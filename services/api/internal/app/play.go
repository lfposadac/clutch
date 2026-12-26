package app

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"github.com/lfposadac/clutch/services/api/internal/domain"
)

// Seeded es un jugador con su semilla (1 es la mejor).
type Seeded struct {
	UserID string
	Seed   int
}

type GameResult struct {
	A, B           string
	ScoreA, ScoreB int
}

// Engine es el puerto hacia el motor de brackets (servicio Rust).
type Engine interface {
	Generate(ctx context.Context, format domain.Format, players []Seeded) ([]*domain.Match, error)
	Standings(ctx context.Context, players []Seeded, results []GameResult) ([]domain.StandingRow, error)
}

// Brackets es el puerto de persistencia de las partidas. Start y Play corren
// en una transacción que bloquea el torneo.
type Brackets interface {
	Start(ctx context.Context, tournamentID string,
		build func(domain.Tournament, []domain.Registration) ([]*domain.Match, map[string]int, error)) (domain.Tournament, error)
	Play(ctx context.Context, matchID string, fn func(domain.Tournament, *domain.Bracket, *domain.Match) error) (domain.Tournament, error)
	List(ctx context.Context, tournamentID string) ([]*domain.Match, error)
	Seeds(ctx context.Context, tournamentID string) ([]Seeded, error)
}

type Playing struct {
	Organizing *Organizing
	Brackets   Brackets
	Engine     Engine
	NewID      func() string
}

// shuffle da semillas al azar (criptográfico: nadie puede predecir el cruce).
func shuffle(ids []string) []string {
	out := append([]string(nil), ids...)
	for i := len(out) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			panic(err) // crypto/rand no falla en sistemas soportados
		}
		j := int(n.Int64())
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// Start arma el bracket con los jugadores que hicieron check-in (los demás
// quedan fuera) y pone el torneo en juego.
func (p *Playing) Start(ctx context.Context, userID, tournamentID string) (domain.Tournament, error) {
	if _, err := p.Organizing.manage(ctx, userID, tournamentID); err != nil {
		return domain.Tournament{}, err
	}
	return p.Brackets.Start(ctx, tournamentID, func(t domain.Tournament, regs []domain.Registration) ([]*domain.Match, map[string]int, error) {
		var ids []string
		for _, r := range regs {
			if r.CheckedIn {
				ids = append(ids, r.UserID)
			}
		}
		if err := domain.CanStart(t, len(ids)); err != nil {
			return nil, nil, err
		}
		seeds := map[string]int{}
		players := make([]Seeded, 0, len(ids))
		for i, id := range shuffle(ids) {
			seeds[id] = i + 1
			players = append(players, Seeded{UserID: id, Seed: i + 1})
		}
		matches, err := p.Engine.Generate(ctx, t.Format, players)
		if err != nil {
			return nil, nil, fmt.Errorf("motor de brackets: %w", err)
		}
		for _, m := range matches {
			m.ID = p.NewID()
		}
		b, err := domain.NewBracket(t.Format, matches)
		if err != nil {
			return nil, nil, fmt.Errorf("respuesta del motor inválida: %w", err)
		}
		return b.Matches, seeds, nil
	})
}

func inProgress(t domain.Tournament) error {
	if t.Status != domain.StatusInProgress {
		return &domain.RuleError{Message: "el torneo no está en juego"}
	}
	return nil
}

// Report: un jugador de la partida da su marcador.
func (p *Playing) Report(ctx context.Context, userID, matchID string, s domain.Score) (*domain.Match, error) {
	var out *domain.Match
	_, err := p.Brackets.Play(ctx, matchID, func(t domain.Tournament, b *domain.Bracket, m *domain.Match) error {
		out = m
		if err := inProgress(t); err != nil {
			return err
		}
		return b.Report(m, userID, s)
	})
	return out, err
}

// Resolve: staff o más de la organización fija el resultado.
func (p *Playing) Resolve(ctx context.Context, userID, matchID string, s domain.Score) (*domain.Match, error) {
	var out *domain.Match
	_, err := p.Brackets.Play(ctx, matchID, func(t domain.Tournament, b *domain.Bracket, m *domain.Match) error {
		out = m
		if _, err := p.Organizing.role(ctx, t.OrgID, userID, domain.RoleStaff); err != nil {
			return err
		}
		if err := inProgress(t); err != nil {
			return err
		}
		return b.Resolve(m, s, userID, time.Now().UTC())
	})
	return out, err
}

func (p *Playing) Matches(ctx context.Context, viewerID, tournamentID string) ([]*domain.Match, error) {
	if _, err := p.Organizing.Tournament(ctx, viewerID, tournamentID); err != nil {
		return nil, err
	}
	return p.Brackets.List(ctx, tournamentID)
}

// Standings: tabla de una liga, calculada por el motor con los resultados.
func (p *Playing) Standings(ctx context.Context, viewerID, tournamentID string) ([]domain.StandingRow, error) {
	t, err := p.Organizing.Tournament(ctx, viewerID, tournamentID)
	if err != nil {
		return nil, err
	}
	if t.Format != domain.RoundRobin {
		return nil, &domain.RuleError{Message: "la tabla de posiciones es solo para ligas"}
	}
	players, err := p.Brackets.Seeds(ctx, tournamentID)
	if err != nil || len(players) == 0 {
		return []domain.StandingRow{}, err
	}
	matches, err := p.Brackets.List(ctx, tournamentID)
	if err != nil {
		return nil, err
	}
	handles := map[string]string{}
	var results []GameResult
	for _, m := range matches {
		for _, s := range m.Slots {
			handles[s.UserID] = s.Handle
		}
		if m.Status == domain.MatchCompleted && m.Score != nil {
			results = append(results, GameResult{A: m.Slots[0].UserID, B: m.Slots[1].UserID, ScoreA: m.Score.A, ScoreB: m.Score.B})
		}
	}
	rows, err := p.Engine.Standings(ctx, players, results)
	if err != nil {
		return nil, fmt.Errorf("motor de brackets: %w", err)
	}
	for i := range rows {
		rows[i].Handle = handles[rows[i].UserID]
	}
	return rows, nil
}
