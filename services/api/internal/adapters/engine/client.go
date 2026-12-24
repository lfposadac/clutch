// Package engine es el adaptador hacia el motor de brackets en Rust. Sus
// respuestas se tratan como datos externos: se validan antes de usarlas.
package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/lfposadac/clutch/services/api/internal/app"
	"github.com/lfposadac/clutch/services/api/internal/domain"
)

type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{BaseURL: baseURL, Token: token, HTTP: &http.Client{Timeout: 5 * time.Second}}
}

type participant struct {
	ID   string `json:"id"`
	Seed int    `json:"seed"`
}

type slot struct {
	Participant *string `json:"participant"`
	Empty       bool    `json:"empty"`
}

type link struct {
	MatchID string `json:"match_id"`
	Slot    int    `json:"slot"`
}

type match struct {
	ID       string  `json:"id"`
	Stage    string  `json:"stage"`
	Round    int     `json:"round"`
	Position int     `json:"position"`
	Kind     string  `json:"kind"`
	Slots    [2]slot `json:"slots"`
	WinnerTo *link   `json:"winner_to"`
	LoserTo  *link   `json:"loser_to"`
}

type bracketOut struct {
	Matches []match `json:"matches"`
}

func (c *Client) post(ctx context.Context, path string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(data, &e)
		return fmt.Errorf("HTTP %d: %s", res.StatusCode, e.Error)
	}
	return json.Unmarshal(data, out)
}

func toLink(l *link) *domain.MatchLink {
	if l == nil {
		return nil
	}
	return &domain.MatchLink{Code: l.MatchID, Slot: l.Slot}
}

var errInvalid = errors.New("respuesta del motor inválida")

func (c *Client) Generate(ctx context.Context, format domain.Format, players []app.Seeded) ([]*domain.Match, error) {
	in := struct {
		Format       domain.Format `json:"format"`
		Participants []participant `json:"participants"`
	}{Format: format}
	known := map[string]bool{}
	for _, p := range players {
		in.Participants = append(in.Participants, participant{ID: p.UserID, Seed: p.Seed})
		known[p.UserID] = true
	}
	var out bracketOut
	if err := c.post(ctx, "/v1/brackets", in, &out); err != nil {
		return nil, err
	}
	// Cota holgada: eliminación ≤ 2·(cuadro de potencia de 2) ≤ 4n; liga ≤ n².
	limit := 4 * len(players)
	if format == domain.RoundRobin {
		limit = len(players) * len(players)
	}
	if len(out.Matches) == 0 || len(out.Matches) > limit {
		return nil, fmt.Errorf("%w: %d partidas", errInvalid, len(out.Matches))
	}
	codes := map[string]bool{}
	ms := make([]*domain.Match, 0, len(out.Matches))
	for _, m := range out.Matches {
		if m.ID == "" || len(m.ID) > 16 || codes[m.ID] {
			return nil, fmt.Errorf("%w: código %q", errInvalid, m.ID)
		}
		codes[m.ID] = true
		dm := &domain.Match{Code: m.ID, Stage: m.Stage, Round: m.Round, Position: m.Position,
			Bye: m.Kind == "bye", Void: m.Kind == "void", WinnerTo: toLink(m.WinnerTo), LoserTo: toLink(m.LoserTo)}
		for i, s := range m.Slots {
			dm.Slots[i].Empty = s.Empty
			if s.Participant != nil {
				if !known[*s.Participant] {
					return nil, fmt.Errorf("%w: participante desconocido", errInvalid)
				}
				dm.Slots[i].UserID = *s.Participant
			}
		}
		ms = append(ms, dm)
	}
	return ms, nil
}

type standingRow struct {
	Rank         int    `json:"rank"`
	Participant  string `json:"participant"`
	Played       int    `json:"played"`
	Wins         int    `json:"wins"`
	Draws        int    `json:"draws"`
	Losses       int    `json:"losses"`
	Points       int    `json:"points"`
	ScoreFor     int    `json:"score_for"`
	ScoreAgainst int    `json:"score_against"`
	ScoreDiff    int    `json:"score_diff"`
}

func (c *Client) Standings(ctx context.Context, players []app.Seeded, results []app.GameResult) ([]domain.StandingRow, error) {
	type result struct {
		A      string `json:"a"`
		B      string `json:"b"`
		ScoreA int    `json:"score_a"`
		ScoreB int    `json:"score_b"`
	}
	in := struct {
		Participants []participant `json:"participants"`
		Results      []result      `json:"results"`
	}{Results: []result{}}
	for _, p := range players {
		in.Participants = append(in.Participants, participant{ID: p.UserID, Seed: p.Seed})
	}
	for _, r := range results {
		in.Results = append(in.Results, result{r.A, r.B, r.ScoreA, r.ScoreB})
	}
	var out []standingRow
	if err := c.post(ctx, "/v1/standings", in, &out); err != nil {
		return nil, err
	}
	rows := make([]domain.StandingRow, 0, len(out))
	for _, r := range out {
		rows = append(rows, domain.StandingRow{Rank: r.Rank, UserID: r.Participant, Played: r.Played, Wins: r.Wins, Draws: r.Draws,
			Losses: r.Losses, Points: r.Points, ScoreFor: r.ScoreFor, ScoreAgainst: r.ScoreAgainst, ScoreDiff: r.ScoreDiff})
	}
	return rows, nil
}
