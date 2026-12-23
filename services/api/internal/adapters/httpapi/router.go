// Package httpapi es el adaptador HTTP: traduce peticiones a casos de uso y
// errores a RFC 9457. No contiene reglas de negocio.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"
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
}

type server struct {
	log  *slog.Logger
	db   Pinger
	spec []byte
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
	}
}

// Routes devuelve las rutas públicas (para la prueba de contrato).
func Routes(d Deps) []Route { return (&server{log: d.Log, db: d.DB, spec: d.Spec}).routes() }

// New arma el handler con su cadena de middleware.
func New(d Deps) http.Handler {
	s := &server{log: d.Log, db: d.DB, spec: d.Spec}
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
