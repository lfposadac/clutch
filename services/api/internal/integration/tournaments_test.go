package integration

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (e *env) org(token, name string) string {
	return e.expect(e.do("POST", "/v1/orgs", token, map[string]any{"name": fmt.Sprintf("%s %d", name, time.Now().UnixNano())}), 201).obj()["id"].(string)
}

func tournamentBody(name string) map[string]any {
	return map[string]any{"name": name, "game": "valorant", "format": "single_elimination", "region": "co",
		"max_players": 8, "starts_at": time.Now().Add(48 * time.Hour).UTC().Format(time.RFC3339)}
}

func (e *env) tournament(token, org string) string {
	return e.expect(e.do("POST", "/v1/orgs/"+org+"/tournaments", token, tournamentBody("Copa Medellín")), 201).obj()["id"].(string)
}

func TestTournamentLifecycleAndVisibility(t *testing.T) {
	e := setup(t)
	owner := e.player("org")["access_token"].(string)
	org := e.org(owner, "Clutch Medellín")
	id := e.tournament(owner, org)

	// Borrador: invisible para el público y para quien no es miembro.
	e.expect(e.do("GET", "/v1/tournaments/"+id, "", nil), 404)
	stranger := e.player("extra")["access_token"].(string)
	e.expect(e.do("GET", "/v1/tournaments/"+id, stranger, nil), 404)
	got := e.expect(e.do("GET", "/v1/tournaments/"+id, owner, nil), 200).obj()
	assert.Equal(t, "draft", got["status"])

	// Abrir inscripciones lo hace público.
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/status", owner, map[string]any{"status": "registration"}), 200)
	e.expect(e.do("GET", "/v1/tournaments/"+id, "", nil), 200)
	var found bool
	for _, x := range func() []map[string]any {
		var l []map[string]any
		r := e.expect(e.do("GET", "/v1/tournaments?game=valorant&status=registration&region=CO", "", nil), 200)
		require.NoError(t, jsonUnmarshal(r.body, &l))
		return l
	}() {
		found = found || x["id"] == id
	}
	assert.True(t, found)

	// Transiciones inválidas y edición después del check-in.
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/status", owner, map[string]any{"status": "in_progress"}), 409)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/status", owner, map[string]any{"status": "check_in"}), 200)
	e.expect(e.do("PATCH", "/v1/tournaments/"+id, owner, tournamentBody("Otro nombre")), 409)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/status", owner, map[string]any{"status": "cancelled"}), 200)
}

func TestOrganizationsAreIsolated(t *testing.T) {
	e := setup(t)
	a := e.player("orga")["access_token"].(string)
	b := e.player("orgb")["access_token"].(string)
	orgA := e.org(a, "Organización A")
	id := e.tournament(a, orgA)

	// B no ve, no edita, no crea ni administra nada de A: 404, sin revelar que existe.
	e.expect(e.do("GET", "/v1/orgs/"+orgA+"/tournaments", b, nil), 404)
	e.expect(e.do("POST", "/v1/orgs/"+orgA+"/tournaments", b, tournamentBody("Intruso")), 404)
	e.expect(e.do("PATCH", "/v1/tournaments/"+id, b, tournamentBody("Intruso")), 404)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/status", b, map[string]any{"status": "cancelled"}), 404)
	e.expect(e.do("POST", "/v1/orgs/"+orgA+"/members", b, map[string]any{"handle": "x", "role": "owner"}), 404)
	e.expect(e.do("GET", "/v1/tournaments/no-es-uuid", a, nil), 404)

	var mine []map[string]any
	require.NoError(t, jsonUnmarshal(e.expect(e.do("GET", "/v1/orgs", b, nil), 200).body, &mine))
	assert.Empty(t, mine)
}

func TestRolesWithinAnOrganization(t *testing.T) {
	e := setup(t)
	owner := e.player("dueno")["access_token"].(string)
	staffSession := e.player("staff")
	staff := staffSession["access_token"].(string)
	staffHandle := e.expect(e.do("GET", "/v1/me", staff, nil), 200).obj()["handle"].(string)
	org := e.org(owner, "Organización con roles")

	e.expect(e.do("POST", "/v1/orgs/"+org+"/members", owner, map[string]any{"handle": "nadie-asi", "role": "staff"}), 400)
	e.expect(e.do("POST", "/v1/orgs/"+org+"/members", owner, map[string]any{"handle": staffHandle, "role": "superadmin"}), 400)
	e.expect(e.do("POST", "/v1/orgs/"+org+"/members", owner, map[string]any{"handle": staffHandle, "role": "staff"}), 204)

	// Staff crea y maneja torneos, pero no administra miembros.
	id := e.tournament(staff, org)
	e.expect(e.do("POST", "/v1/tournaments/"+id+"/status", staff, map[string]any{"status": "registration"}), 200)
	e.expect(e.do("POST", "/v1/orgs/"+org+"/members", staff, map[string]any{"handle": staffHandle, "role": "admin"}), 403)

	// Un admin no puede nombrar dueños.
	e.expect(e.do("POST", "/v1/orgs/"+org+"/members", owner, map[string]any{"handle": staffHandle, "role": "admin"}), 204)
	e.expect(e.do("POST", "/v1/orgs/"+org+"/members", staff, map[string]any{"handle": staffHandle, "role": "owner"}), 403)
}

func TestTournamentValidationAndDuplicateOrg(t *testing.T) {
	e := setup(t)
	owner := e.player("val")["access_token"].(string)
	name := fmt.Sprintf("Liga %d", time.Now().UnixNano())
	org := e.expect(e.do("POST", "/v1/orgs", owner, map[string]any{"name": name}), 201).obj()["id"].(string)
	e.expect(e.do("POST", "/v1/orgs", owner, map[string]any{"name": name}), 409)

	bad := tournamentBody("x")
	bad["format"], bad["max_players"], bad["starts_at"] = "round_robin", 64, "2020-01-01T00:00:00Z"
	r := e.expect(e.do("POST", "/v1/orgs/"+org+"/tournaments", owner, bad), 400)
	assert.Len(t, r.obj()["errors"], 3)
}
