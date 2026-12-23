package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lfposadac/clutch/services/api/internal/app"
	"github.com/lfposadac/clutch/services/api/internal/domain"
)

func fake(t *testing.T, status int, body string) *Client {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer secreto", r.Header.Get("Authorization"))
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return New(srv.URL, "secreto")
}

var two = []app.Seeded{{UserID: "a", Seed: 1}, {UserID: "b", Seed: 2}}

func TestGenerateAcceptsAValidBracket(t *testing.T) {
	c := fake(t, 200, `{"matches":[{"id":"W1-1","stage":"winners","round":1,"position":1,"kind":"normal",
		"slots":[{"participant":"a","empty":false},{"participant":"b","empty":false}],"winner_to":null,"loser_to":null}]}`)
	ms, err := c.Generate(context.Background(), domain.SingleElimination, two)
	require.NoError(t, err)
	require.Len(t, ms, 1)
	assert.Equal(t, "a", ms[0].Slots[0].UserID)
}

func TestGenerateRejectsBadResponses(t *testing.T) {
	cases := map[string]string{
		"sin partidas":           `{"matches":[]}`,
		"participante ajeno":     `{"matches":[{"id":"W1-1","kind":"normal","slots":[{"participant":"x"},{"participant":"b"}]}]}`,
		"código repetido":        `{"matches":[{"id":"W1-1","kind":"normal","slots":[{},{}]},{"id":"W1-1","kind":"normal","slots":[{},{}]}]}`,
		"código demasiado largo": `{"matches":[{"id":"ABCDEFGHIJKLMNOPQ","kind":"normal","slots":[{},{}]}]}`,
		"no es JSON":             `<html>`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := fake(t, 200, body).Generate(context.Background(), domain.SingleElimination, two)
			assert.Error(t, err)
		})
	}
}

func TestGeneratePropagatesEngineErrors(t *testing.T) {
	_, err := fake(t, 422, `{"error":"formato inválido"}`).Generate(context.Background(), domain.SingleElimination, two)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "422")
}
