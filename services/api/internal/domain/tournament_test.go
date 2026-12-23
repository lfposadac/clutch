package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRoles(t *testing.T) {
	assert.True(t, RoleOwner.Can(RoleAdmin))
	assert.True(t, RoleAdmin.Can(RoleStaff))
	assert.False(t, RoleStaff.Can(RoleAdmin))
	assert.False(t, Role("").Can(RoleStaff))
	assert.False(t, Role("root").Can(RoleStaff))
}

func TestSlugify(t *testing.T) {
	assert.Equal(t, "liga-ninos-de-medellin-2027", Slugify("  Liga Niños de Medellín 2027! "))
	assert.Error(t, ValidateOrgName("!!!"))
	assert.NoError(t, ValidateOrgName("Clutch Medellín"))
}

func TestTournamentValidation(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	ok := TournamentInput{Name: " Copa Antioquia ", Game: "valorant", Format: SingleElimination, Region: "CO", MaxPlayers: 16, StartsAt: now.Add(time.Hour)}
	assert.NoError(t, ok.Validate(now))
	assert.Equal(t, "Copa Antioquia", ok.Name)
	assert.Equal(t, "co", ok.Region)

	bad := TournamentInput{Name: "x", Game: "tetris", Format: "swiss", Region: "es", MaxPlayers: 1, StartsAt: now}
	err := bad.Validate(now)
	var fields []string
	for _, e := range err.(interface{ Unwrap() []error }).Unwrap() {
		fields = append(fields, e.(*ValidationError).Field)
	}
	assert.ElementsMatch(t, []string{"name", "game", "format", "max_players", "region", "starts_at"}, fields)

	rr := ok
	rr.Format, rr.MaxPlayers = RoundRobin, 33
	assert.Error(t, rr.Validate(now))
	de := ok
	de.Format, de.MaxPlayers = DoubleElimination, 2
	assert.Error(t, de.Validate(now))
}

func TestTransitions(t *testing.T) {
	tests := []struct {
		from, to Status
		ok       bool
	}{
		{StatusDraft, StatusRegistration, true},
		{StatusRegistration, StatusCheckIn, true},
		{StatusCheckIn, StatusRegistration, true},
		{StatusRegistration, StatusCancelled, true},
		{StatusDraft, StatusCheckIn, false},
		{StatusCheckIn, StatusInProgress, false}, // solo al arrancar
		{StatusInProgress, StatusCancelled, false},
		{StatusCompleted, StatusRegistration, false},
		{StatusRegistration, StatusCompleted, false},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.ok, CanTransition(tt.from, tt.to), "%s → %s", tt.from, tt.to)
	}
	assert.True(t, Editable(StatusRegistration))
	assert.False(t, Editable(StatusCheckIn))
	assert.False(t, Public(StatusDraft))
}
