package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/lfposadac/clutch/services/api/internal/app"
	"github.com/lfposadac/clutch/services/api/internal/domain"
)

// TokenVerifier valida un access token y devuelve el ID del usuario.
type TokenVerifier interface {
	Verify(token string, now time.Time) (string, error)
}

const userKey ctxKey = iota + 100

// UserID devuelve el usuario autenticado de la petición.
func UserID(ctx context.Context) string {
	id, _ := ctx.Value(userKey).(string)
	return id
}

// authed exige un access token válido. El ID del usuario sale del token, nunca del cuerpo.
func (s *server) authed(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || raw == "" {
			w.Header().Set("WWW-Authenticate", `Bearer realm="clutch"`)
			writeProblem(w, r, http.StatusUnauthorized, "No autorizado", "Falta el token de acceso")
			return
		}
		sub, err := s.tokens.Verify(raw, s.now())
		if err != nil {
			w.Header().Set("WWW-Authenticate", `Bearer realm="clutch", error="invalid_token"`)
			writeProblem(w, r, http.StatusUnauthorized, "No autorizado", "Token inválido o vencido")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey, sub)))
	}
}

type userOut struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Handle    string    `json:"handle"`
	CreatedAt time.Time `json:"created_at"`
}

func toUser(u domain.User) userOut {
	return userOut{ID: u.ID, Email: u.Email, Handle: u.Handle, CreatedAt: u.CreatedAt}
}

func (s *server) register(w http.ResponseWriter, r *http.Request) {
	var in app.RegisterInput
	if err := decode(r, &in); err != nil {
		fail(w, r, s.log, err)
		return
	}
	sess, err := s.auth.Register(r.Context(), in)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, sess)
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decode(r, &in); err != nil {
		fail(w, r, s.log, err)
		return
	}
	sess, err := s.auth.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

type refreshIn struct {
	RefreshToken string `json:"refresh_token"`
}

func (s *server) refresh(w http.ResponseWriter, r *http.Request) {
	var in refreshIn
	if err := decode(r, &in); err != nil {
		fail(w, r, s.log, err)
		return
	}
	sess, err := s.auth.Rotate(r.Context(), in.RefreshToken)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	var in refreshIn
	if err := decode(r, &in); err != nil {
		fail(w, r, s.log, err)
		return
	}
	if err := s.auth.Logout(r.Context(), in.RefreshToken); err != nil {
		fail(w, r, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) me(w http.ResponseWriter, r *http.Request) {
	u, err := s.auth.Me(r.Context(), UserID(r.Context()))
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, toUser(u))
}
