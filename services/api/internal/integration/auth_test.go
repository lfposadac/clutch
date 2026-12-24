package integration

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterLoginAndMe(t *testing.T) {
	e := setup(t)
	email := fmt.Sprintf("Ana%d@Clutch.Test", time.Now().UnixNano())
	handle := fmt.Sprintf("ana%d", time.Now().UnixNano()%1000000)
	s := e.expect(e.do("POST", "/v1/auth/register", "", map[string]any{"email": email, "handle": handle, "password": pw}), 201).obj()
	assert.Equal(t, "Bearer", s["token_type"])

	me := e.expect(e.do("GET", "/v1/me", s["access_token"].(string), nil), 200).obj()
	assert.Equal(t, handle, me["handle"])
	assert.NotContains(t, me, "password_hash")

	// Correo en otro formato: es la misma cuenta.
	e.expect(e.do("POST", "/v1/auth/login", "", map[string]any{"email": " " + email + " ", "password": pw}), 200)
	e.expect(e.do("POST", "/v1/auth/register", "", map[string]any{"email": email, "handle": "otro" + handle[3:], "password": pw}), 409)
}

func TestLoginErrorsDoNotRevealAccounts(t *testing.T) {
	e := setup(t)
	s := e.player("bea")
	me := e.expect(e.do("GET", "/v1/me", s["access_token"].(string), nil), 200).obj()
	wrong := e.expect(e.do("POST", "/v1/auth/login", "", map[string]any{"email": me["email"], "password": "otra clave cualquiera"}), 401)
	missing := e.expect(e.do("POST", "/v1/auth/login", "", map[string]any{"email": "nadie@clutch.test", "password": "otra clave cualquiera"}), 401)
	assert.Equal(t, wrong.obj()["detail"], missing.obj()["detail"])
}

func TestValidationErrorsListEveryField(t *testing.T) {
	e := setup(t)
	r := e.expect(e.do("POST", "/v1/auth/register", "", map[string]any{"email": "malo", "handle": "x", "password": "corta"}), 400)
	fields := []string{}
	for _, f := range r.obj()["errors"].([]any) {
		fields = append(fields, f.(map[string]any)["field"].(string))
	}
	assert.ElementsMatch(t, []string{"email", "handle", "password"}, fields)

	e.expect(e.do("POST", "/v1/auth/register", "", map[string]any{"email": "a@b.co", "handle": "abc", "password": pw, "role": "admin"}), 400)
}

func TestRefreshRotatesAndReuseRevokesTheSession(t *testing.T) {
	e := setup(t)
	first := e.player("cami")
	r1 := first["refresh_token"].(string)

	second := e.expect(e.do("POST", "/v1/auth/refresh", "", map[string]any{"refresh_token": r1}), 200).obj()
	r2 := second["refresh_token"].(string)
	assert.NotEqual(t, r1, r2)

	// Alguien reutiliza el token viejo (robado): se revoca toda la sesión.
	e.expect(e.do("POST", "/v1/auth/refresh", "", map[string]any{"refresh_token": r1}), 401)
	e.expect(e.do("POST", "/v1/auth/refresh", "", map[string]any{"refresh_token": r2}), 401)
}

func TestConcurrentRefreshOnlyOneWins(t *testing.T) {
	e := setup(t)
	r := e.player("dani")["refresh_token"].(string)
	var wg sync.WaitGroup
	codes := make([]int, 8)
	for i := range codes {
		wg.Go(func() { codes[i] = e.do("POST", "/v1/auth/refresh", "", map[string]any{"refresh_token": r}).code })
	}
	wg.Wait()
	ok := 0
	for _, c := range codes {
		if c == 200 {
			ok++
		}
	}
	assert.Equal(t, 1, ok, "un refresh token sirve una sola vez: %v", codes)
}

func TestLogoutRevokesAndIsIdempotent(t *testing.T) {
	e := setup(t)
	r := e.player("eli")["refresh_token"].(string)
	e.expect(e.do("POST", "/v1/auth/logout", "", map[string]any{"refresh_token": r}), 204)
	e.expect(e.do("POST", "/v1/auth/logout", "", map[string]any{"refresh_token": r}), 204)
	e.expect(e.do("POST", "/v1/auth/logout", "", map[string]any{"refresh_token": "inventado"}), 204)
	e.expect(e.do("POST", "/v1/auth/refresh", "", map[string]any{"refresh_token": r}), 401)
}

func TestProtectedRoutesNeedAValidToken(t *testing.T) {
	e := setup(t)
	e.expect(e.do("GET", "/v1/me", "", nil), 401)
	e.expect(e.do("GET", "/v1/me", "eyJhbGciOiJub25lIn0.eyJzdWIiOiJ4In0.", nil), 401)
}

func TestLoginIsRateLimitedPerIP(t *testing.T) {
	e := setup(t)
	var last int
	for range 11 {
		last = e.do("POST", "/v1/auth/login", "", map[string]any{"email": "x@clutch.test", "password": "intento-fallido"}).code
	}
	require.Equal(t, 429, last)
}
