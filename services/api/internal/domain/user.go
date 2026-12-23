// Package domain contiene las entidades y reglas de Clutch. No conoce HTTP,
// SQL ni criptografía: solo datos y validaciones.
package domain

import (
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type User struct {
	ID        string
	Email     string
	Handle    string // alias público del jugador
	CreatedAt time.Time
}

// ValidationError es un dato de entrada inválido; Field dice cuál.
type ValidationError struct {
	Field, Message string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

var handleRe = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,24}$`)

// NormalizeEmail recorta espacios y pasa a minúsculas.
func NormalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func ValidateEmail(email string) error {
	a, err := mail.ParseAddress(email)
	if err != nil || a.Address != email || len(email) > 254 {
		return &ValidationError{"email", "correo inválido"}
	}
	return nil
}

// ValidateHandle: el alias es público (aparece en los brackets).
func ValidateHandle(handle string) error {
	if !handleRe.MatchString(handle) {
		return &ValidationError{"handle", "el alias tiene de 3 a 24 letras, números, punto, guion o guion bajo"}
	}
	return nil
}

// ValidatePassword sigue NIST SP 800-63B: largo mínimo, sin reglas de
// composición, y que no repita datos de la propia cuenta.
func ValidatePassword(password, email, handle string) error {
	n := utf8.RuneCountInString(password)
	switch {
	case n < 10:
		return &ValidationError{"password", "la contraseña debe tener al menos 10 caracteres"}
	case n > 128:
		return &ValidationError{"password", "la contraseña tiene máximo 128 caracteres"}
	case strings.EqualFold(password, email) || strings.EqualFold(password, handle):
		return &ValidationError{"password", "la contraseña no puede ser tu correo ni tu alias"}
	}
	return nil
}
