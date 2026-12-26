package httpapi

import (
	"net/http"
	"time"

	"github.com/lfposadac/clutch/services/api/internal/domain"
)

type playerOut struct {
	UserID string `json:"user_id,omitempty"`
	Handle string `json:"handle,omitempty"`
	Empty  bool   `json:"empty"`
}

type matchOut struct {
	ID       string             `json:"id"`
	Code     string             `json:"code"`
	Stage    string             `json:"stage"`
	Round    int                `json:"round"`
	Position int                `json:"position"`
	Status   domain.MatchStatus `json:"status"`
	Bye      bool               `json:"bye"`
	Players  [2]playerOut       `json:"players"`
	Score    *domain.Score      `json:"score"`
	WinnerID string             `json:"winner_id,omitempty"`
	// Reported dice quién ya reportó, sin mostrar el marcador que dio.
	Reported [2]bool `json:"reported"`
	// Resolution: la organización fijó el resultado (bitácora de resoluciones).
	Resolution *resolutionOut `json:"resolution"`
}

type resolutionOut struct {
	UserID string    `json:"user_id,omitempty"`
	Handle string    `json:"handle,omitempty"`
	At     time.Time `json:"at"`
}

func toMatch(m *domain.Match) matchOut {
	out := matchOut{ID: m.ID, Code: m.Code, Stage: m.Stage, Round: m.Round, Position: m.Position, Status: m.Status,
		Bye: m.Bye, Score: m.Score, WinnerID: m.WinnerID, Reported: [2]bool{m.Reports[0] != nil, m.Reports[1] != nil}}
	for i, s := range m.Slots {
		out.Players[i] = playerOut{UserID: s.UserID, Handle: s.Handle, Empty: s.Empty}
	}
	if m.ResolvedAt != nil {
		out.Resolution = &resolutionOut{UserID: m.ResolvedBy, Handle: m.ResolvedByHandle, At: *m.ResolvedAt}
	}
	return out
}

func (s *server) start(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	t, err := s.play.Start(r.Context(), UserID(r.Context()), id)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, toTournament(t))
}

func (s *server) listMatches(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	ms, err := s.play.Matches(r.Context(), UserID(r.Context()), id)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	out := make([]matchOut, 0, len(ms))
	for _, m := range ms {
		out = append(out, toMatch(m))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) standings(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	rows, err := s.play.Standings(r.Context(), UserID(r.Context()), id)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *server) score(w http.ResponseWriter, r *http.Request, f func(userID, matchID string, sc domain.Score) (*domain.Match, error)) {
	id, err := pathID(r, "id")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	var in domain.Score
	if err := decode(r, &in); err != nil {
		fail(w, r, s.log, err)
		return
	}
	m, err := f(UserID(r.Context()), id, in)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, toMatch(m))
}

func (s *server) report(w http.ResponseWriter, r *http.Request) {
	s.score(w, r, func(u, m string, sc domain.Score) (*domain.Match, error) { return s.play.Report(r.Context(), u, m, sc) })
}

func (s *server) resolve(w http.ResponseWriter, r *http.Request) {
	s.score(w, r, func(u, m string, sc domain.Score) (*domain.Match, error) {
		return s.play.Resolve(r.Context(), u, m, sc)
	})
}
