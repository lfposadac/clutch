package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

func handler(db Pinger) http.Handler {
	return New(Deps{Log: slog.New(slog.NewTextHandler(io.Discard, nil)), DB: db, Spec: []byte("openapi: 3.1.0\n"),
		CORSOrigins: []string{"https://consola.clutch.example"}})
}

func do(h http.Handler, method, path string, header map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealthAndReadiness(t *testing.T) {
	assert.Equal(t, http.StatusOK, do(handler(fakeDB{}), "GET", "/healthz", nil).Code)
	assert.Equal(t, http.StatusOK, do(handler(fakeDB{}), "GET", "/readyz", nil).Code)

	rec := do(handler(fakeDB{err: errors.New("conexión rechazada en 10.0.0.5")}), "GET", "/readyz", nil)
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
	assert.NotContains(t, rec.Body.String(), "10.0.0.5", "el error interno no sale al cliente")
}

func TestProblemDetailsFor404(t *testing.T) {
	rec := do(handler(fakeDB{}), "GET", "/no-existe", map[string]string{"X-Request-ID": "req-12345678"})
	require.Equal(t, http.StatusNotFound, rec.Code)
	var p Problem
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &p))
	assert.Equal(t, Problem{Type: "about:blank", Title: "No encontrado", Status: 404, Detail: "La ruta no existe", Instance: "req-12345678"}, p)
}

func TestSecurityHeaders(t *testing.T) {
	rec := do(handler(fakeDB{}), "GET", "/healthz", nil)
	h := rec.Header()
	assert.Equal(t, "nosniff", h.Get("X-Content-Type-Options"))
	assert.Equal(t, "default-src 'none'; frame-ancestors 'none'", h.Get("Content-Security-Policy"))
	assert.Equal(t, "no-store", h.Get("Cache-Control"))
	assert.Len(t, h.Get("X-Request-ID"), 24)
}

func TestRequestIDIsSanitized(t *testing.T) {
	rec := do(handler(fakeDB{}), "GET", "/healthz", map[string]string{"X-Request-ID": "<script>alert(1)</script>"})
	assert.NotContains(t, rec.Header().Get("X-Request-ID"), "<")
}

func TestCORSOnlyForAllowedOrigins(t *testing.T) {
	ok := do(handler(fakeDB{}), "OPTIONS", "/healthz", map[string]string{"Origin": "https://consola.clutch.example"})
	assert.Equal(t, http.StatusNoContent, ok.Code)
	assert.Equal(t, "https://consola.clutch.example", ok.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, ok.Header().Get("Access-Control-Allow-Credentials"))

	evil := do(handler(fakeDB{}), "GET", "/healthz", map[string]string{"Origin": "https://evil.example"})
	assert.Empty(t, evil.Header().Get("Access-Control-Allow-Origin"))
}

func TestDocsServeEmbeddedSwaggerUI(t *testing.T) {
	h := handler(fakeDB{})
	page := do(h, "GET", "/docs", nil)
	require.Equal(t, http.StatusOK, page.Code)
	assert.Contains(t, page.Body.String(), `src="/docs/swagger-ui-bundle.js"`)
	assert.Contains(t, page.Header().Get("Content-Security-Policy"), "script-src 'self'")
	assert.NotContains(t, page.Header().Get("Content-Security-Policy"), "http")

	js := do(h, "GET", "/docs/swagger-ui-bundle.js", nil)
	assert.Equal(t, http.StatusOK, js.Code)
	assert.Greater(t, js.Body.Len(), 100_000)
	assert.Equal(t, http.StatusNotFound, do(h, "GET", "/docs/..%2f..%2fgo.mod", nil).Code)
	assert.Equal(t, http.StatusNotFound, do(h, "GET", "/docs/otro.js", nil).Code)

	spec := do(h, "GET", "/openapi.yaml", nil)
	assert.True(t, strings.HasPrefix(spec.Body.String(), "openapi: 3.1.0"))
}

func TestRecoverHidesPanics(t *testing.T) {
	h := withRequestID(withRecover(slog.New(slog.NewTextHandler(io.Discard, nil)), http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("secreto interno")
	})))
	rec := do(h, "GET", "/", nil)
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.NotContains(t, rec.Body.String(), "secreto")
}

func TestBodyLimit(t *testing.T) {
	h := withBodyLimit(10, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		var tooBig *http.MaxBytesError
		assert.ErrorAs(t, err, &tooBig)
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/", strings.NewReader(strings.Repeat("x", 11))))
}
