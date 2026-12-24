package httpapi

import (
	"net/http"
	"time"
)

type registrationOut struct {
	UserID       string    `json:"user_id"`
	Handle       string    `json:"handle"`
	CheckedIn    bool      `json:"checked_in"`
	RegisteredAt time.Time `json:"registered_at"`
}

func (s *server) listRegistrations(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	regs, err := s.reg.List(r.Context(), UserID(r.Context()), id)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	out := make([]registrationOut, 0, len(regs))
	for _, x := range regs {
		out = append(out, registrationOut{UserID: x.UserID, Handle: x.Handle, CheckedIn: x.CheckedIn, RegisteredAt: x.RegisteredAt})
	}
	writeJSON(w, http.StatusOK, out)
}

// action ejecuta una acción del jugador sobre un torneo y responde 204 (o code).
func (s *server) action(w http.ResponseWriter, r *http.Request, code int, f func(userID, tournamentID string) error) {
	id, err := pathID(r, "id")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	if err := f(UserID(r.Context()), id); err != nil {
		fail(w, r, s.log, err)
		return
	}
	w.WriteHeader(code)
}

func (s *server) join(w http.ResponseWriter, r *http.Request) {
	s.action(w, r, http.StatusCreated, func(u, t string) error { return s.reg.Join(r.Context(), u, t) })
}

func (s *server) leave(w http.ResponseWriter, r *http.Request) {
	s.action(w, r, http.StatusNoContent, func(u, t string) error { return s.reg.Leave(r.Context(), u, t) })
}

func (s *server) checkIn(w http.ResponseWriter, r *http.Request) {
	s.action(w, r, http.StatusNoContent, func(u, t string) error { return s.reg.CheckIn(r.Context(), u, t) })
}

func (s *server) kick(w http.ResponseWriter, r *http.Request) {
	player, err := pathID(r, "user")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	s.action(w, r, http.StatusNoContent, func(u, t string) error { return s.reg.Kick(r.Context(), u, t, player) })
}
