package integration

import (
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func needEngine(t *testing.T) {
	if os.Getenv("TEST_ENGINE_URL") == "" {
		t.Skip("TEST_ENGINE_URL no definida (motor Rust)")
	}
}

type contender struct{ token, id string }

// readyTournament: torneo en check-in con n jugadores que confirmaron.
func (e *env) readyTournament(owner, format string, n int) (string, []contender) {
	org := e.org(owner, "Org partidas")
	body := tournamentBody("Copa partidas")
	body["format"], body["max_players"] = format, 16
	id := e.expect(e.do("POST", "/v1/orgs/"+org+"/tournaments", owner, body), 201).obj()["id"].(string)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/status", owner, map[string]any{"status": "registration"}), 200)
	ps := make([]contender, n)
	for i := range ps {
		tok := e.player("jug")["access_token"].(string)
		ps[i] = contender{tok, e.expect(e.do("GET", "/v1/me", tok, nil), 200).obj()["id"].(string)}
		e.expect(e.do("POST", "/v1/tournaments/"+id+"/registrations", tok, nil), 201)
	}
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/status", owner, map[string]any{"status": "check_in"}), 200)
	for _, p := range ps {
		e.expect(e.do("POST", "/v1/tournaments/"+id+"/check-in", p.token, nil), 204)
	}
	return id, ps
}

func (e *env) matches(id string) []map[string]any {
	var ms []map[string]any
	require.NoError(e.t, jsonUnmarshal(e.expect(e.do("GET", "/v1/tournaments/"+id+"/matches", "", nil), 200).body, &ms))
	return ms
}

func firstReady(ms []map[string]any) map[string]any {
	for _, m := range ms {
		if m["status"] == "ready" {
			return m
		}
	}
	return nil
}

func player(m map[string]any, i int) string {
	return m["players"].([]any)[i].(map[string]any)["user_id"].(string)
}

func TestSingleEliminationPlayedByThePlayers(t *testing.T) {
	needEngine(t)
	e := setup(t)
	owner := e.player("org")["access_token"].(string)
	id, ps := e.readyTournament(owner, "single_elimination", 5)
	// Uno más se inscribe pero no confirma: queda fuera del bracket.
	late := e.player("tarde")["access_token"].(string)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/status", owner, map[string]any{"status": "registration"}), 200)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/registrations", late, nil), 201)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/status", owner, map[string]any{"status": "check_in"}), 200)

	tok := map[string]string{}
	for _, p := range ps {
		tok[p.id] = p.token
	}
	assert.Equal(t, "in_progress", e.expect(e.do("POST", "/v1/tournaments/"+id+"/start", owner, nil), 200).obj()["status"])
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/start", owner, nil), 409)

	ms := e.matches(id)
	require.Len(t, ms, 7) // cuadro de 8: 3 byes
	byes := 0
	for _, m := range ms {
		if m["bye"] == true {
			byes++
			assert.Equal(t, "completed", m["status"])
		}
	}
	assert.Equal(t, 3, byes)

	// Los dos jugadores reportan lo mismo; siempre gana el cupo A.
	for played := 0; played < 4; played++ {
		m := firstReady(e.matches(id))
		require.NotNil(t, m, "debería haber una partida lista")
		a, b := player(m, 0), player(m, 1)
		r := e.expect(e.do("POST", "/v1/matches/"+m["id"].(string)+"/report", tok[a], map[string]any{"score_a": 2, "score_b": 1}), 200).obj()
		assert.Equal(t, "reported", r["status"])
		assert.Equal(t, []any{true, false}, r["reported"])
		assert.Nil(t, r["score"], "el marcador no se publica hasta que coinciden")
		r = e.expect(e.do("POST", "/v1/matches/"+m["id"].(string)+"/report", tok[b], map[string]any{"score_a": 2, "score_b": 1}), 200).obj()
		assert.Equal(t, "completed", r["status"])
		assert.Equal(t, a, r["winner_id"])
	}
	assert.Nil(t, firstReady(e.matches(id)))
	assert.Equal(t, "completed", e.expect(e.do("GET", "/v1/tournaments/"+id, "", nil), 200).obj()["status"])
	e.expect(e.do("GET", "/v1/tournaments/"+id+"/standings", "", nil), 409) // solo ligas
}

func TestDisputesAndPermissions(t *testing.T) {
	needEngine(t)
	e := setup(t)
	owner := e.player("org")["access_token"].(string)
	id, ps := e.readyTournament(owner, "single_elimination", 2)
	outsider := e.player("fuera")["access_token"].(string)

	e.expect(e.do("POST", "/v1/tournaments/"+id+"/start", outsider, nil), 404)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/start", owner, nil), 200)
	m := firstReady(e.matches(id))
	mid := m["id"].(string)

	e.expect(e.do("POST", "/v1/matches/"+mid+"/report", outsider, map[string]any{"score_a": 1, "score_b": 0}), 409)
	e.expect(e.do("POST", "/v1/matches/"+mid+"/report", ps[0].token, map[string]any{"score_a": 1, "score_b": 1}), 400)
	e.expect(e.do("POST", "/v1/matches/"+mid+"/report", ps[0].token, map[string]any{"score_a": 3, "score_b": 0}), 200)
	r := e.expect(e.do("POST", "/v1/matches/"+mid+"/report", ps[1].token, map[string]any{"score_a": 0, "score_b": 3}), 200).obj()
	assert.Equal(t, "disputed", r["status"])

	// Solo la organización decide una disputa.
	e.expect(e.do("POST", "/v1/matches/"+mid+"/resolve", ps[0].token, map[string]any{"score_a": 3, "score_b": 0}), 404)
	e.expect(e.do("POST", "/v1/matches/"+mid+"/resolve", outsider, map[string]any{"score_a": 3, "score_b": 0}), 404)
	r = e.expect(e.do("POST", "/v1/matches/"+mid+"/resolve", owner, map[string]any{"score_a": 0, "score_b": 3}), 200).obj()
	assert.Equal(t, "completed", r["status"])
	// Bitácora de resoluciones: queda quién de la organización decidió y cuándo.
	res, ok := r["resolution"].(map[string]any)
	require.True(t, ok, "la partida resuelta trae su resolución")
	assert.True(t, strings.HasPrefix(res["handle"].(string), "org_"), "el alias de quien resolvió")
	assert.NotEmpty(t, res["at"])
	e.expect(e.do("POST", "/v1/matches/"+mid+"/resolve", owner, map[string]any{"score_a": 3, "score_b": 0}), 409)
	e.expect(e.do("POST", "/v1/matches/00000000-0000-4000-8000-000000000000/report", owner, map[string]any{"score_a": 1, "score_b": 0}), 404)
}

func TestStartNeedsCheckInAndPlayers(t *testing.T) {
	needEngine(t)
	e := setup(t)
	owner := e.player("org")["access_token"].(string)
	id, _ := e.readyTournament(owner, "double_elimination", 2)
	r := e.expect(e.do("POST", "/v1/tournaments/"+id+"/start", owner, nil), 409)
	assert.Contains(t, string(r.body), "al menos 3")
}

func TestDoubleEliminationResolvedToTheEnd(t *testing.T) {
	needEngine(t)
	e := setup(t)
	owner := e.player("org")["access_token"].(string)
	id, _ := e.readyTournament(owner, "double_elimination", 6)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/start", owner, nil), 200)
	played := 0
	for m := firstReady(e.matches(id)); m != nil; m = firstReady(e.matches(id)) {
		e.expect(e.do("POST", "/v1/matches/"+m["id"].(string)+"/resolve", owner, map[string]any{"score_a": 0, "score_b": 1}), 200)
		played++
		require.Less(t, played, 20)
	}
	assert.Equal(t, "completed", e.expect(e.do("GET", "/v1/tournaments/"+id, "", nil), 200).obj()["status"])
	assert.GreaterOrEqual(t, played, 2*6-3) // sin reinicio: 2n-3 o 2n-2 partidas
}

func TestRoundRobinStandings(t *testing.T) {
	needEngine(t)
	e := setup(t)
	owner := e.player("org")["access_token"].(string)
	id, ps := e.readyTournament(owner, "round_robin", 3)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/start", owner, nil), 200)
	ms := e.matches(id)
	require.Len(t, ms, 3)
	// ps[0] gana todo; un empate entre los otros dos.
	for _, m := range ms {
		a, b := player(m, 0), player(m, 1)
		score := map[string]any{"score_a": 1, "score_b": 1}
		if a == ps[0].id {
			score = map[string]any{"score_a": 2, "score_b": 0}
		} else if b == ps[0].id {
			score = map[string]any{"score_a": 0, "score_b": 2}
		}
		e.expect(e.do("POST", "/v1/matches/"+m["id"].(string)+"/resolve", owner, score), 200)
	}
	var table []map[string]any
	require.NoError(t, jsonUnmarshal(e.expect(e.do("GET", "/v1/tournaments/"+id+"/standings", "", nil), 200).body, &table))
	require.Len(t, table, 3)
	assert.Equal(t, ps[0].id, table[0]["user_id"])
	assert.EqualValues(t, 6, table[0]["points"])
	assert.NotEmpty(t, table[0]["handle"])
	assert.EqualValues(t, 1, table[1]["draws"])
	assert.Equal(t, "completed", e.expect(e.do("GET", "/v1/tournaments/"+id, "", nil), 200).obj()["status"])
}

func TestSimultaneousReportsAreSerialized(t *testing.T) {
	needEngine(t)
	e := setup(t)
	owner := e.player("org")["access_token"].(string)
	id, ps := e.readyTournament(owner, "single_elimination", 2)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/start", owner, nil), 200)
	mid := firstReady(e.matches(id))["id"].(string)
	var wg sync.WaitGroup
	for _, p := range ps {
		wg.Go(func() {
			e.do("POST", "/v1/matches/"+mid+"/report", p.token, map[string]any{"score_a": 1, "score_b": 0})
		})
	}
	wg.Wait()
	m := e.matches(id)[0]
	assert.Equal(t, "completed", m["status"], "los dos reportes cuentan aunque lleguen a la vez")
}
