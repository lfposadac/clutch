package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// threePlayers es lo que devuelve el motor para 3 jugadores en eliminación
// simple: el 1 tiene bye y ya está en la final.
func threePlayers() []*Match {
	return []*Match{
		{ID: "m1", Code: "W1-1", Bye: true, Slots: [2]MatchSlot{{UserID: "p1"}, {Empty: true}}, WinnerTo: &MatchLink{"W2-1", 0}},
		{ID: "m2", Code: "W1-2", Slots: [2]MatchSlot{{UserID: "p2"}, {UserID: "p3"}}, WinnerTo: &MatchLink{"W2-1", 1}},
		{ID: "m3", Code: "W2-1", Slots: [2]MatchSlot{{UserID: "p1"}, {}}},
	}
}

func TestByesResolveThemselves(t *testing.T) {
	b, err := NewBracket(SingleElimination, threePlayers())
	require.NoError(t, err)
	assert.Equal(t, MatchCompleted, b.Matches[0].Status)
	assert.Equal(t, "p1", b.Matches[0].WinnerID)
	assert.Equal(t, MatchReady, b.Matches[1].Status)
	assert.Equal(t, MatchPending, b.Matches[2].Status)
	assert.Len(t, b.Events, 1)
}

func TestReportAgreeAdvancesWinner(t *testing.T) {
	b, _ := NewBracket(SingleElimination, threePlayers())
	semi, final := b.Matches[1], b.Matches[2]
	require.NoError(t, b.Report(semi, "p2", Score{2, 1}))
	assert.Equal(t, MatchReported, semi.Status)
	assert.ErrorIs(t, b.Report(semi, "p1", Score{2, 1}), ErrNotParticipant)
	require.NoError(t, b.Report(semi, "p3", Score{2, 1}))
	assert.Equal(t, MatchCompleted, semi.Status)
	assert.Equal(t, "p2", final.Slots[1].UserID)
	assert.Equal(t, MatchReady, final.Status)

	require.NoError(t, b.Resolve(final, Score{0, 3}, "org", time.Unix(0, 0)))
	assert.Equal(t, "org", final.ResolvedBy, "la resolución queda registrada")
	require.NotNil(t, final.ResolvedAt)
	assert.True(t, b.Done())
	assert.Equal(t, "p2", b.Champion())
	assert.Error(t, b.Report(final, "p1", Score{1, 0}), "ya tiene resultado")
}

func TestDisagreementIsADispute(t *testing.T) {
	b, _ := NewBracket(SingleElimination, threePlayers())
	semi := b.Matches[1]
	require.NoError(t, b.Report(semi, "p2", Score{2, 0}))
	require.NoError(t, b.Report(semi, "p3", Score{0, 2}))
	assert.Equal(t, MatchDisputed, semi.Status)
	assert.ErrorContains(t, b.Report(semi, "p2", Score{2, 0}), "disputa")
	require.NoError(t, b.Resolve(semi, Score{0, 2}, "org", time.Unix(0, 0)))
	assert.Equal(t, "p3", semi.WinnerID)
}

func TestScoreRules(t *testing.T) {
	b, _ := NewBracket(SingleElimination, threePlayers())
	semi := b.Matches[1]
	assert.ErrorContains(t, b.Report(semi, "p2", Score{1, 1}), "empates")
	assert.Error(t, b.Report(semi, "p2", Score{-1, 0}))
	assert.Error(t, b.Report(semi, "p2", Score{MaxScore + 1, 0}))
	assert.Error(t, b.Resolve(b.Matches[2], Score{1, 0}, "org", time.Unix(0, 0)), "la final no tiene a sus dos jugadores")

	league, _ := NewBracket(RoundRobin, []*Match{{ID: "r", Code: "R1-1", Slots: [2]MatchSlot{{UserID: "a"}, {UserID: "b"}}}})
	require.NoError(t, league.Resolve(league.Matches[0], Score{1, 1}, "org", time.Unix(0, 0)))
	assert.Empty(t, league.Matches[0].WinnerID)
	assert.True(t, league.Done())
	assert.Empty(t, league.Champion())
}

func TestLoserGoesToLosersBracketAndVoidsCascade(t *testing.T) {
	ms := []*Match{
		{ID: "a", Code: "W1-1", Slots: [2]MatchSlot{{UserID: "p1"}, {UserID: "p2"}}, WinnerTo: &MatchLink{"GF", 0}, LoserTo: &MatchLink{"L1-1", 0}},
		{ID: "b", Code: "L1-1", Bye: true, Slots: [2]MatchSlot{{}, {Empty: true}}, WinnerTo: &MatchLink{"GF", 1}},
		{ID: "c", Code: "V", Void: true, Slots: [2]MatchSlot{{Empty: true}, {Empty: true}}},
		{ID: "d", Code: "GF"},
	}
	b, err := NewBracket(DoubleElimination, ms)
	require.NoError(t, err)
	assert.Equal(t, MatchVoid, ms[2].Status)
	require.NoError(t, b.Resolve(ms[0], Score{1, 0}, "org", time.Unix(0, 0)))
	// El perdedor cae a un bye del cuadro de perdedores y avanza solo a la final.
	assert.Equal(t, MatchCompleted, ms[1].Status)
	assert.Equal(t, [2]string{"p1", "p2"}, [2]string{ms[3].Slots[0].UserID, ms[3].Slots[1].UserID})
	assert.Equal(t, MatchReady, ms[3].Status)

	_, err = NewBracket(SingleElimination, []*Match{{Code: "X", WinnerTo: &MatchLink{"nada", 0}}})
	assert.Error(t, err)
}
