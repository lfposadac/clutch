package webhook

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSignAndVerify(t *testing.T) {
	secret, body := []byte("whsec_x"), []byte(`{"type":"match.completed"}`)
	now := time.Unix(1_800_000_000, 0)
	h := Sign(secret, now, body)
	assert.Regexp(t, `^t=1800000000,v1=[0-9a-f]{64}$`, h)
	require.NoError(t, Verify(secret, h, body, now.Add(time.Minute), 5*time.Minute))

	assert.Error(t, Verify(secret, h, []byte(`{"type":"otro"}`), now, 5*time.Minute), "cuerpo cambiado")
	assert.Error(t, Verify([]byte("otro"), h, body, now, 5*time.Minute), "otro secreto")
	assert.Error(t, Verify(secret, h, body, now.Add(10*time.Minute), 5*time.Minute), "reenvío viejo")
	assert.Error(t, Verify(secret, "t=1800000060"+h[12:], body, now, 5*time.Minute), "marca cambiada")
	assert.Error(t, Verify(secret, "basura", body, now, 5*time.Minute))
}

func TestClientRefusesPrivateAddresses(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()
	tlsCfg := srv.Client().Transport.(*http.Transport).TLSClientConfig

	_, err := NewClient(false, tlsCfg).Get(srv.URL) // 127.0.0.1
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrBlocked), err)

	res, err := NewClient(true, tlsCfg).Get(srv.URL)
	require.NoError(t, err)
	res.Body.Close()
}

func TestClientDoesNotFollowRedirects(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://169.254.169.254/latest/meta-data/", http.StatusFound)
	}))
	defer srv.Close()
	c := NewClient(true, srv.Client().Transport.(*http.Transport).TLSClientConfig)
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL, nil)
	res, err := c.Do(req)
	require.NoError(t, err)
	res.Body.Close()
	assert.Equal(t, http.StatusFound, res.StatusCode, "la redirección cuenta como fallo, no se sigue")
}
