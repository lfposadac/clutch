package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRegistrationRules(t *testing.T) {
	open := Tournament{Status: StatusRegistration, MaxPlayers: 2}
	assert.NoError(t, CanRegister(open, 1))
	assert.ErrorContains(t, CanRegister(open, 2), "lleno")
	assert.ErrorContains(t, CanRegister(Tournament{Status: StatusCheckIn, MaxPlayers: 8}, 0), "no están abiertas")

	assert.NoError(t, CanWithdraw(StatusCheckIn))
	assert.Error(t, CanWithdraw(StatusInProgress))
	assert.NoError(t, CanCheckIn(StatusCheckIn))
	assert.Error(t, CanCheckIn(StatusRegistration))
}
