package integration

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openTournament crea un torneo con inscripciones abiertas y cupo max.
func (e *env) openTournament(owner string, max int) string {
	org := e.org(owner, "Org inscripciones")
	body := tournamentBody("Copa inscripciones")
	body["max_players"] = max
	id := e.expect(e.do("POST", "/v1/orgs/"+org+"/tournaments", owner, body), 201).obj()["id"].(string)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/status", owner, map[string]any{"status": "registration"}), 200)
	return id
}

func TestRegistrationAndCheckIn(t *testing.T) {
	e := setup(t)
	owner := e.player("org")["access_token"].(string)
	id := e.openTournament(owner, 4)
	p1 := e.player("uno")["access_token"].(string)
	p2 := e.player("dos")["access_token"].(string)

	e.expect(e.do("POST", "/v1/tournaments/"+id+"/registrations", p1, nil), 201)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/registrations", p1, nil), 409) // ya inscrito
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/registrations", p2, nil), 201)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/check-in", p1, nil), 409) // check-in cerrado

	assert.EqualValues(t, 2, e.expect(e.do("GET", "/v1/tournaments/"+id, "", nil), 200).obj()["registered"])
	var regs []map[string]any
	r := e.expect(e.do("GET", "/v1/tournaments/"+id+"/registrations", "", nil), 200)
	require.NoError(t, jsonUnmarshal(r.body, &regs))
	require.Len(t, regs, 2)
	assert.NotContains(t, string(r.body), "@", "la lista pública no lleva correos")

	e.expect(e.do("POST", "/v1/tournaments/"+id+"/status", owner, map[string]any{"status": "check_in"}), 200)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/registrations", e.player("tarde")["access_token"].(string), nil), 409)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/check-in", p1, nil), 204)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/check-in", p1, nil), 204)    // idempotente
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/check-in", owner, nil), 409) // no inscrito
	e.expect(e.do("DELETE", "/v1/tournaments/"+id+"/registrations/me", p2, nil), 204)
	e.expect(e.do("DELETE", "/v1/tournaments/"+id+"/registrations/me", p2, nil), 404)

	require.NoError(t, jsonUnmarshal(e.expect(e.do("GET", "/v1/tournaments/"+id+"/registrations", "", nil), 200).body, &regs))
	require.Len(t, regs, 1)
	assert.Equal(t, true, regs[0]["checked_in"])
}

func TestCapacityHoldsUnderConcurrency(t *testing.T) {
	e := setup(t)
	owner := e.player("org")["access_token"].(string)
	id := e.openTournament(owner, 3)
	tokens := make([]string, 10)
	for i := range tokens {
		tokens[i] = e.player("fila")["access_token"].(string)
	}
	codes := make([]int, len(tokens))
	var wg sync.WaitGroup
	for i, tok := range tokens {
		wg.Go(func() { codes[i] = e.do("POST", "/v1/tournaments/"+id+"/registrations", tok, nil).code })
	}
	wg.Wait()
	ok := 0
	for _, c := range codes {
		if c == 201 {
			ok++
		} else {
			assert.Equal(t, 409, c)
		}
	}
	assert.Equal(t, 3, ok, "cupo de 3: %v", codes)
	assert.EqualValues(t, 3, e.expect(e.do("GET", "/v1/tournaments/"+id, "", nil), 200).obj()["registered"])
}

func TestKickAndIsolation(t *testing.T) {
	e := setup(t)
	owner := e.player("org")["access_token"].(string)
	id := e.openTournament(owner, 8)
	player := e.player("jug")
	tok := player["access_token"].(string)
	uid := e.expect(e.do("GET", "/v1/me", tok, nil), 200).obj()["id"].(string)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/registrations", tok, nil), 201)

	other := e.player("otra")["access_token"].(string)
	e.expect(e.do("DELETE", "/v1/tournaments/"+id+"/registrations/"+uid, other, nil), 404) // no es de su organización
	e.expect(e.do("DELETE", "/v1/tournaments/"+id+"/registrations/"+uid, tok, nil), 404)   // un jugador no saca a otros
	e.expect(e.do("DELETE", "/v1/tournaments/"+id+"/registrations/"+uid, owner, nil), 204)

	// Un borrador no admite inscripciones ni se deja listar.
	org := e.org(owner, "Org borrador")
	draft := e.tournament(owner, org)
	e.expect(e.do("POST", "/v1/tournaments/"+draft+"/registrations", tok, nil), 404)
	e.expect(e.do("GET", "/v1/tournaments/"+draft+"/registrations", tok, nil), 404)
}
