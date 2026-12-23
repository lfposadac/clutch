// Package httpapi es el adaptador HTTP: traduce peticiones a casos de uso y
// errores a RFC 9457. No contiene reglas de negocio.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/lfposadac/clutch/services/api/internal/app"
)

// Pinger comprueba que la base de datos responde (readiness).
type Pinger interface {
	Ping(ctx context.Context) error
}

type Deps struct {
	Log         *slog.Logger
	DB          Pinger
	Spec        []byte
	CORSOrigins []string
	Auth        *app.Auth
	Organizing  *app.Organizing
	Registering *app.Registering
	Playing     *app.Playing
	Webhooks    *app.Webhooks
	Tokens      TokenVerifier
	Now         func() time.Time
}

type server struct {
	log    *slog.Logger
	db     Pinger
	spec   []byte
	auth   *app.Auth
	org    *app.Organizing
	reg    *app.Registering
	play   *app.Playing
	hooks  *app.Webhooks
	tokens TokenVerifier
	now    func() time.Time
	// Límites por IP: credenciales (fuerza bruta) y renovación (más holgado).
	credLimit, refreshLimit *rateLimiter
}

func newServer(d Deps) *server {
	now := d.Now
	if now == nil {
		now = time.Now
	}
	return &server{log: d.Log, db: d.DB, spec: d.Spec, auth: d.Auth, org: d.Organizing, reg: d.Registering, play: d.Playing, hooks: d.Webhooks, tokens: d.Tokens, now: now,
		credLimit: newRateLimiter(10, 5*time.Minute), refreshLimit: newRateLimiter(60, 5*time.Minute)}
}

// Route es una ruta registrada. La lista es la fuente para el router y para
// la prueba que la compara con openapi.yaml.
type Route struct {
	Method, Path string
	handler      http.HandlerFunc
}

func (s *server) routes() []Route {
	return []Route{
		{"GET", "/healthz", s.health},
		{"GET", "/readyz", s.ready},
		{"GET", "/openapi.yaml", s.openapi},
		{"GET", "/docs", s.docs},
		{"GET", "/docs/{file}", s.docsAsset},
		{"POST", "/v1/auth/register", s.credLimit.wrap(s.register)},
		{"POST", "/v1/auth/login", s.credLimit.wrap(s.login)},
		{"POST", "/v1/auth/refresh", s.refreshLimit.wrap(s.refresh)},
		{"POST", "/v1/auth/logout", s.refreshLimit.wrap(s.logout)},
		{"GET", "/v1/me", s.authed(s.me)},
		{"POST", "/v1/orgs", s.authed(s.createOrg)},
		{"GET", "/v1/orgs", s.authed(s.myOrgs)},
		{"POST", "/v1/orgs/{org}/members", s.authed(s.addMember)},
		{"GET", "/v1/orgs/{org}/tournaments", s.authed(s.orgTournaments)},
		{"POST", "/v1/orgs/{org}/tournaments", s.authed(s.createTournament)},
		{"GET", "/v1/tournaments", s.publicTournaments},
		{"GET", "/v1/tournaments/{id}", s.maybeAuthed(s.getTournament)},
		{"PATCH", "/v1/tournaments/{id}", s.authed(s.updateTournament)},
		{"POST", "/v1/tournaments/{id}/status", s.authed(s.changeStatus)},
		{"GET", "/v1/tournaments/{id}/registrations", s.maybeAuthed(s.listRegistrations)},
		{"POST", "/v1/tournaments/{id}/registrations", s.authed(s.join)},
		{"DELETE", "/v1/tournaments/{id}/registrations/me", s.authed(s.leave)},
		{"DELETE", "/v1/tournaments/{id}/registrations/{user}", s.authed(s.kick)},
		{"POST", "/v1/tournaments/{id}/check-in", s.authed(s.checkIn)},
		{"POST", "/v1/tournaments/{id}/start", s.authed(s.start)},
		{"GET", "/v1/tournaments/{id}/matches", s.maybeAuthed(s.listMatches)},
		{"GET", "/v1/tournaments/{id}/standings", s.maybeAuthed(s.standings)},
		{"POST", "/v1/matches/{id}/report", s.authed(s.report)},
		{"POST", "/v1/matches/{id}/resolve", s.authed(s.resolve)},
		{"GET", "/v1/orgs/{org}/webhooks", s.authed(s.listWebhooks)},
		{"POST", "/v1/orgs/{org}/webhooks", s.authed(s.createWebhook)},
		{"DELETE", "/v1/orgs/{org}/webhooks/{webhook}", s.authed(s.deleteWebhook)},
		{"GET", "/v1/orgs/{org}/webhooks/{webhook}/deliveries", s.authed(s.webhookDeliveries)},
	}
}

// Routes devuelve las rutas públicas (para la prueba de contrato).
func Routes(d Deps) []Route { return newServer(d).routes() }

// New arma el handler con su cadena de middleware.
func New(d Deps) http.Handler {
	s := newServer(d)
	mux := http.NewServeMux()
	for _, rt := range s.routes() {
		mux.HandleFunc(rt.Method+" "+rt.Path, rt.handler)
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, r, http.StatusNotFound, "No encontrado", "La ruta no existe")
	})
	var h http.Handler = mux
	h = withBodyLimit(1<<20, h)
	h = withCORS(d.CORSOrigins, h)
	h = withSecurityHeaders(h)
	h = withRecover(d.Log, h)
	h = withLogging(d.Log, h)
	h = withRequestID(h)
	return h
}

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		s.log.WarnContext(r.Context(), "base de datos no disponible", "err", err)
		writeProblem(w, r, http.StatusServiceUnavailable, "No disponible", "La base de datos no responde")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
