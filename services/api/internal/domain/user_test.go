package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidations(t *testing.T) {
	assert.NoError(t, ValidateEmail("ana@clutch.gg"))
	assert.Error(t, ValidateEmail("Ana <ana@clutch.gg>"))
	assert.Error(t, ValidateEmail("no-es-correo"))
	assert.Equal(t, "ana@clutch.gg", NormalizeEmail("  Ana@Clutch.GG "))

	assert.NoError(t, ValidateHandle("xX_Sniper.co-Xx"))
	for _, bad := range []string{"ab", "con espacio", "<script>", "ñandú", "abcdefghijklmnopqrstuvwxy"} {
		assert.Error(t, ValidateHandle(bad), bad)
	}

	assert.NoError(t, ValidatePassword("una frase larga y rara", "ana@clutch.gg", "ana"))
	assert.ErrorContains(t, ValidatePassword("corta", "a@b.co", "ana"), "10")
	assert.ErrorContains(t, ValidatePassword("ANA@CLUTCH.GG", "ana@clutch.gg", "ana"), "correo")
}
