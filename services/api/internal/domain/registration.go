package domain

import "time"

// Registration es la inscripción de un jugador. Lo público es el alias.
type Registration struct {
	UserID       string
	Handle       string
	CheckedIn    bool
	RegisteredAt time.Time
}

// CanRegister: inscripciones abiertas y con cupo.
func CanRegister(t Tournament, registered int) error {
	if t.Status != StatusRegistration {
		return &RuleError{"las inscripciones de este torneo no están abiertas"}
	}
	if registered >= t.MaxPlayers {
		return &RuleError{"el torneo ya está lleno"}
	}
	return nil
}

// CanWithdraw: se puede salir hasta que el torneo arranca.
func CanWithdraw(s Status) error {
	if s != StatusRegistration && s != StatusCheckIn {
		return &RuleError{"el torneo ya arrancó o terminó; no se puede salir"}
	}
	return nil
}

// CanCheckIn: solo durante el check-in.
func CanCheckIn(s Status) error {
	if s != StatusCheckIn {
		return &RuleError{"el check-in de este torneo no está abierto"}
	}
	return nil
}

// RuleError es una regla de negocio que impide la acción (HTTP 409).
type RuleError struct{ Message string }

func (e *RuleError) Error() string { return e.Message }
