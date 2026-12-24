package httpapi

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/lfposadac/clutch/services/api/internal/app"
	"github.com/lfposadac/clutch/services/api/internal/domain"
)

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// pathID valida un UUID de la ruta; uno mal formado es "no encontrado".
func pathID(r *http.Request, name string) (string, error) {
	id := strings.ToLower(r.PathValue(name))
	if !uuidRe.MatchString(id) {
		return "", app.ErrNotFound
	}
	return id, nil
}

// maybeAuthed identifica al usuario si manda un token válido, sin exigirlo
// (lecturas públicas que muestran más a los miembros).
func (s *server) maybeAuthed(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
			if sub, err := s.tokens.Verify(raw, s.now()); err == nil {
				r = r.WithContext(context.WithValue(r.Context(), userKey, sub))
			}
		}
		next(w, r)
	}
}

type orgOut struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Slug      string      `json:"slug"`
	Role      domain.Role `json:"role"`
	CreatedAt time.Time   `json:"created_at"`
}

func toOrg(o domain.Organization) orgOut {
	return orgOut{ID: o.ID, Name: o.Name, Slug: o.Slug, Role: o.Role, CreatedAt: o.CreatedAt}
}

type tournamentOut struct {
	ID         string        `json:"id"`
	OrgID      string        `json:"org_id"`
	OrgName    string        `json:"org_name"`
	Name       string        `json:"name"`
	Game       domain.Game   `json:"game"`
	Format     domain.Format `json:"format"`
	Status     domain.Status `json:"status"`
	Region     string        `json:"region"`
	Rules      string        `json:"rules"`
	MaxPlayers int           `json:"max_players"`
	Registered int           `json:"registered"`
	StartsAt   time.Time     `json:"starts_at"`
	CreatedAt  time.Time     `json:"created_at"`
}

func toTournament(t domain.Tournament) tournamentOut {
	return tournamentOut{ID: t.ID, OrgID: t.OrgID, OrgName: t.OrgName, Name: t.Name, Game: t.Game, Format: t.Format,
		Status: t.Status, Region: t.Region, Rules: t.Rules, MaxPlayers: t.MaxPlayers, Registered: t.Registered,
		StartsAt: t.StartsAt, CreatedAt: t.CreatedAt}
}

func toTournaments(ts []domain.Tournament) []tournamentOut {
	out := make([]tournamentOut, 0, len(ts))
	for _, t := range ts {
		out = append(out, toTournament(t))
	}
	return out
}

func (s *server) createOrg(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if err := decode(r, &in); err != nil {
		fail(w, r, s.log, err)
		return
	}
	o, err := s.org.CreateOrg(r.Context(), UserID(r.Context()), in.Name)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, toOrg(o))
}

func (s *server) myOrgs(w http.ResponseWriter, r *http.Request) {
	os, err := s.org.MyOrgs(r.Context(), UserID(r.Context()))
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	out := make([]orgOut, 0, len(os))
	for _, o := range os {
		out = append(out, toOrg(o))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) addMember(w http.ResponseWriter, r *http.Request) {
	orgID, err := pathID(r, "org")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	var in struct {
		Handle string      `json:"handle"`
		Role   domain.Role `json:"role"`
	}
	if err := decode(r, &in); err != nil {
		fail(w, r, s.log, err)
		return
	}
	if err := s.org.AddMember(r.Context(), UserID(r.Context()), orgID, in.Handle, in.Role); err != nil {
		fail(w, r, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) createTournament(w http.ResponseWriter, r *http.Request) {
	orgID, err := pathID(r, "org")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	var in domain.TournamentInput
	if err := decode(r, &in); err != nil {
		fail(w, r, s.log, err)
		return
	}
	t, err := s.org.CreateTournament(r.Context(), UserID(r.Context()), orgID, in)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, toTournament(t))
}

func (s *server) orgTournaments(w http.ResponseWriter, r *http.Request) {
	orgID, err := pathID(r, "org")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	ts, err := s.org.OrgTournaments(r.Context(), UserID(r.Context()), orgID)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, toTournaments(ts))
}

func (s *server) publicTournaments(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	ts, err := s.org.PublicTournaments(r.Context(), app.TournamentFilter{
		Game: domain.Game(q.Get("game")), Status: domain.Status(q.Get("status")), Region: strings.ToLower(q.Get("region")), Limit: limit})
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=15")
	writeJSON(w, http.StatusOK, toTournaments(ts))
}

func (s *server) getTournament(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	t, err := s.org.Tournament(r.Context(), UserID(r.Context()), id)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, toTournament(t))
}

func (s *server) updateTournament(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	var in domain.TournamentInput
	if err := decode(r, &in); err != nil {
		fail(w, r, s.log, err)
		return
	}
	t, err := s.org.UpdateTournament(r.Context(), UserID(r.Context()), id, in)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, toTournament(t))
}

func (s *server) changeStatus(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	var in struct {
		Status domain.Status `json:"status"`
	}
	if err := decode(r, &in); err != nil {
		fail(w, r, s.log, err)
		return
	}
	t, err := s.org.ChangeStatus(r.Context(), UserID(r.Context()), id, in.Status)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, toTournament(t))
}
