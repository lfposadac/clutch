// Package integration prueba la API completa (HTTP + casos de uso +
// PostgreSQL real). Necesita TEST_DATABASE_URL; sin ella se omite.
package integration

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	api "github.com/lfposadac/clutch/services/api"
	"github.com/lfposadac/clutch/services/api/internal/adapters/crypto"
	"github.com/lfposadac/clutch/services/api/internal/adapters/engine"
	"github.com/lfposadac/clutch/services/api/internal/adapters/httpapi"
	"github.com/lfposadac/clutch/services/api/internal/adapters/postgres"
	"github.com/lfposadac/clutch/services/api/internal/adapters/webhook"
	"github.com/lfposadac/clutch/services/api/internal/app"
)

type env struct {
	t    *testing.T
	h    http.Handler
	pool *pgxpool.Pool
	ip   string // cada prueba usa otra IP para no chocar con el límite de intentos
	// sealer cifra los secretos de webhooks; el repartidor de las pruebas lo usa.
	sealer *crypto.Sealer
}

var seq atomic.Int64

func setup(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	ctx := context.Background()
	pool, err := postgres.Open(ctx, url)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	require.NoError(t, postgres.Migrate(ctx, pool))
	// TEST_ENGINE_URL apunta al motor Rust real; sin él se omiten las pruebas de partidas.
	engineURL := os.Getenv("TEST_ENGINE_URL")
	jwt, _, err := crypto.NewJWT("", 15*time.Minute)
	require.NoError(t, err)
	auth := &app.Auth{Users: postgres.Users{DB: pool}, Refresh: postgres.RefreshTokens{DB: pool},
		Hasher: crypto.Argon2id{Memory: 1024, Time: 1, Threads: 1}, Tokens: jwt, Now: time.Now, RefreshTTL: time.Hour}
	eng := engine.New(engineURL, os.Getenv("TEST_ENGINE_TOKEN"))
	sealer, _, err := crypto.NewSealer("")
	require.NoError(t, err)
	organizing := &app.Organizing{Orgs: postgres.Orgs{DB: pool}, Tournaments: postgres.Tournaments{DB: pool}, Now: time.Now}
	h := httpapi.New(httpapi.Deps{Log: slog.New(slog.NewTextHandler(testLog(), nil)), DB: pool, Spec: api.Spec, Auth: auth, Tokens: jwt,
		Organizing: organizing, Registering: &app.Registering{Organizing: organizing, Registrations: postgres.Registrations{DB: pool}},
		Playing:  &app.Playing{Organizing: organizing, Brackets: postgres.Brackets{DB: pool}, Engine: eng, NewID: postgres.NewID},
		Webhooks: &app.Webhooks{Organizing: organizing, Store: postgres.Webhooks{DB: pool}, Sealer: sealer, NewID: postgres.NewID, AAD: webhook.SecretAAD}})
	n := seq.Add(1) + time.Now().UnixNano()%1000*1000
	return &env{t: t, h: h, pool: pool, sealer: sealer, ip: fmt.Sprintf("10.%d.%d.%d", n/65536%256, n/256%256, n%256)}
}

type resp struct {
	code int
	body []byte
}

func (r resp) obj() map[string]any {
	var m map[string]any
	_ = json.Unmarshal(r.body, &m)
	return m
}

func (e *env) do(method, path, token string, body any) resp {
	e.t.Helper()
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(e.t, err)
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rd)
	req.RemoteAddr = e.ip + ":1234"
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return resp{rec.Code, rec.Body.Bytes()}
}

func (e *env) expect(r resp, code int) resp {
	e.t.Helper()
	if r.code != code {
		e.t.Fatalf("esperaba HTTP %d, obtuve %d: %s", code, r.code, r.body)
	}
	return r
}

const pw = "una clave de prueba larga"

// player registra una cuenta nueva y devuelve su sesión.
func (e *env) player(handle string) map[string]any {
	tag := rand.Text()[:10] // único entre ejecuciones: la base de pruebas persiste
	// Cada cuenta desde otra IP: el límite de registros por IP es parte de lo que se prueba aparte.
	ip := e.ip
	e.ip = fmt.Sprintf("10.200.%d.%d", seq.Add(1)%256, len(tag)+int(tag[0]))
	defer func() { e.ip = ip }()
	return e.expect(e.do("POST", "/v1/auth/register", "", map[string]any{
		"email": fmt.Sprintf("%s-%s@clutch.test", handle, tag), "handle": handle + "_" + tag, "password": pw,
	}), 201).obj()
}

func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }

// testLog: con TEST_LOG=1 los registros del servidor salen por stderr.
func testLog() io.Writer {
	if os.Getenv("TEST_LOG") != "" {
		return os.Stderr
	}
	return io.Discard
}
