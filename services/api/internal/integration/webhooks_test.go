package integration

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lfposadac/clutch/services/api/internal/adapters/postgres"
	"github.com/lfposadac/clutch/services/api/internal/adapters/webhook"
)

type received struct {
	event, eventID, signature string
	body                      []byte
}

// receiver es un servidor TLS que hace de LobbyCO. El certificado de
// httptest vale para example.com: el webhook se registra con ese dominio y
// el cliente de la prueba lo conecta al puerto local.
type receiver struct {
	srv    *httptest.Server
	mu     sync.Mutex
	got    []received
	status int
}

func newReceiver(t *testing.T) *receiver {
	r := &receiver{status: 200}
	r.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, _ := io.ReadAll(req.Body)
		r.mu.Lock()
		defer r.mu.Unlock()
		r.got = append(r.got, received{req.Header.Get("Clutch-Event"), req.Header.Get("Clutch-Event-Id"),
			req.Header.Get(webhook.SignatureHeader), body})
		w.WriteHeader(r.status)
	}))
	t.Cleanup(r.srv.Close)
	return r
}

func (r *receiver) url() string {
	_, port, _ := net.SplitHostPort(r.srv.Listener.Addr().String())
	return "https://example.com:" + port + "/hooks/clutch"
}

func (r *receiver) take() []received {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.got
	r.got = nil
	return out
}

func (e *env) dispatcher(r *receiver) *webhook.Dispatcher {
	addr := r.srv.Listener.Addr().String()
	tr := r.srv.Client().Transport.(*http.Transport).Clone()
	tr.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	return &webhook.Dispatcher{Queue: postgres.Webhooks{DB: e.pool}, Secret: e.sealer, Client: &http.Client{Transport: tr},
		Log: slog.New(slog.NewTextHandler(testLog(), nil)), Now: time.Now}
}

func orgOf(e *env, tournament string) string {
	return e.expect(e.do("GET", "/v1/tournaments/"+tournament, "", nil), 200).obj()["org_id"].(string)
}

func allEvents() []string {
	return []string{"tournament.started", "match.completed", "tournament.completed"}
}

func TestWebhooksDeliverSignedEventsOfAPlayedTournament(t *testing.T) {
	needEngine(t)
	e := setup(t)
	rcv := newReceiver(t)
	owner := e.player("org")["access_token"].(string)
	id, ps := e.readyTournament(owner, "single_elimination", 2)
	org := orgOf(e, id)

	created := e.expect(e.do("POST", "/v1/orgs/"+org+"/webhooks", owner, map[string]any{"url": rcv.url(), "events": allEvents()}), 201).obj()
	secret := created["secret"].(string)
	require.True(t, strings.HasPrefix(secret, "whsec_"))
	hook := created["id"].(string)
	list := e.expect(e.do("GET", "/v1/orgs/"+org+"/webhooks", owner, nil), 200)
	assert.NotContains(t, string(list.body), "whsec_", "el secreto solo se muestra al crearlo")

	e.expect(e.do("POST", "/v1/tournaments/"+id+"/start", owner, nil), 200)
	m := firstReady(e.matches(id))
	e.expect(e.do("POST", "/v1/matches/"+m["id"].(string)+"/report", ps[0].token, map[string]any{"score_a": 2, "score_b": 0}), 200)
	e.expect(e.do("POST", "/v1/matches/"+m["id"].(string)+"/report", ps[1].token, map[string]any{"score_a": 2, "score_b": 0}), 200)

	n, err := e.dispatcher(rcv).RunOnce(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 3, n)
	got := rcv.take()
	require.Len(t, got, 3)
	data := map[string]map[string]any{}
	for _, g := range got {
		require.NoError(t, webhook.Verify([]byte(secret), g.signature, g.body, time.Now(), 5*time.Minute), g.event)
		assert.NotContains(t, string(g.body), "@", "los eventos no llevan correos")
		var ev map[string]any
		require.NoError(t, jsonUnmarshal(g.body, &ev))
		assert.Equal(t, g.eventID, ev["id"])
		assert.Equal(t, g.event, ev["type"])
		data[g.event] = ev["data"].(map[string]any)
	}
	require.Len(t, data, 3)
	assert.Equal(t, id, data["tournament.started"]["tournament_id"])
	assert.EqualValues(t, 2, data["tournament.started"]["players"])
	assert.Equal(t, player(m, 0), data["match.completed"]["winner_id"])
	assert.Equal(t, player(m, 0), data["tournament.completed"]["champion"].(map[string]any)["user_id"])
	assert.NotEmpty(t, data["tournament.completed"]["champion"].(map[string]any)["handle"])

	n, err = e.dispatcher(rcv).RunOnce(context.Background())
	require.NoError(t, err)
	assert.Zero(t, n, "lo entregado no se repite")
	var ds []map[string]any
	require.NoError(t, jsonUnmarshal(e.expect(e.do("GET", "/v1/orgs/"+org+"/webhooks/"+hook+"/deliveries", owner, nil), 200).body, &ds))
	require.Len(t, ds, 3)
	for _, d := range ds {
		assert.Equal(t, "delivered", d["status"])
		assert.EqualValues(t, 200, d["last_status"])
	}
}

func TestWebhookOnlyGetsItsEventsAndRetries(t *testing.T) {
	needEngine(t)
	e := setup(t)
	rcv := newReceiver(t)
	owner := e.player("org")["access_token"].(string)
	id, _ := e.readyTournament(owner, "single_elimination", 2)
	org := orgOf(e, id)
	hook := e.expect(e.do("POST", "/v1/orgs/"+org+"/webhooks", owner,
		map[string]any{"url": rcv.url(), "events": []string{"tournament.completed"}}), 201).obj()["id"].(string)

	e.expect(e.do("POST", "/v1/tournaments/"+id+"/start", owner, nil), 200)
	m := firstReady(e.matches(id))
	e.expect(e.do("POST", "/v1/matches/"+m["id"].(string)+"/resolve", owner, map[string]any{"score_a": 0, "score_b": 1}), 200)

	rcv.status = http.StatusServiceUnavailable
	d := e.dispatcher(rcv)
	n, err := d.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, n, "solo el evento suscrito")
	first := rcv.take()[0]
	assert.Equal(t, "tournament.completed", first.event)

	var ds []map[string]any
	require.NoError(t, jsonUnmarshal(e.expect(e.do("GET", "/v1/orgs/"+org+"/webhooks/"+hook+"/deliveries", owner, nil), 200).body, &ds))
	assert.Equal(t, "pending", ds[0]["status"])
	assert.EqualValues(t, 1, ds[0]["attempts"])
	assert.EqualValues(t, 503, ds[0]["last_status"])
	n, _ = d.RunOnce(context.Background())
	assert.Zero(t, n, "el reintento espera su turno")

	_, err = e.pool.Exec(context.Background(), `UPDATE webhook_deliveries SET next_attempt_at=now() WHERE webhook_id=$1`, hook)
	require.NoError(t, err)
	rcv.status = http.StatusNoContent
	n, _ = d.RunOnce(context.Background())
	require.Equal(t, 1, n)
	assert.Equal(t, first.eventID, rcv.take()[0].eventID, "el reintento lleva el mismo id de evento")
}

func TestWebhookPermissionsAndValidation(t *testing.T) {
	e := setup(t)
	owner := e.player("dueno")["access_token"].(string)
	org := e.org(owner, "Org webhooks")
	staffUser := e.player("staff")
	staff := staffUser["access_token"].(string)
	handle := e.expect(e.do("GET", "/v1/me", staff, nil), 200).obj()["handle"].(string)
	e.expect(e.do("POST", "/v1/orgs/"+org+"/members", owner, map[string]any{"handle": handle, "role": "staff"}), 204)
	stranger := e.player("ajeno")["access_token"].(string)
	otherOrg := e.org(stranger, "Otra org")
	body := map[string]any{"url": "https://lobbyco.example/hooks", "events": []string{"match.completed"}}

	e.expect(e.do("POST", "/v1/orgs/"+org+"/webhooks", staff, body), 403)
	e.expect(e.do("POST", "/v1/orgs/"+org+"/webhooks", stranger, body), 404)
	e.expect(e.do("POST", "/v1/orgs/"+org+"/webhooks", "", body), 401)
	hook := e.expect(e.do("POST", "/v1/orgs/"+org+"/webhooks", owner, body), 201).obj()["id"].(string)

	// Otra organización no ve, ni borra, ni lee entregas de este webhook.
	e.expect(e.do("GET", "/v1/orgs/"+org+"/webhooks", stranger, nil), 404)
	e.expect(e.do("DELETE", "/v1/orgs/"+otherOrg+"/webhooks/"+hook, stranger, nil), 404)
	e.expect(e.do("GET", "/v1/orgs/"+otherOrg+"/webhooks/"+hook+"/deliveries", stranger, nil), 404)
	e.expect(e.do("GET", "/v1/orgs/"+org+"/webhooks", staff, nil), 403)

	for _, u := range []string{"http://lobbyco.example/h", "https://127.0.0.1/h", "https://169.254.169.254/latest", "https://localhost/h"} {
		e.expect(e.do("POST", "/v1/orgs/"+org+"/webhooks", owner, map[string]any{"url": u, "events": []string{"match.completed"}}), 400)
	}
	e.expect(e.do("POST", "/v1/orgs/"+org+"/webhooks", owner, map[string]any{"url": "https://a.example/", "events": []string{"x"}}), 400)

	for range 9 {
		e.expect(e.do("POST", "/v1/orgs/"+org+"/webhooks", owner, body), 201)
	}
	e.expect(e.do("POST", "/v1/orgs/"+org+"/webhooks", owner, body), 409)

	e.expect(e.do("DELETE", "/v1/orgs/"+org+"/webhooks/"+hook, owner, nil), 204)
	e.expect(e.do("DELETE", "/v1/orgs/"+org+"/webhooks/"+hook, owner, nil), 404)
}
