// Package app contiene los casos de uso. Depende del dominio y de puertos
// (interfaces); los adaptadores los implementan.
package app

import "errors"

// Errores de los casos de uso. El adaptador HTTP los traduce a códigos.
var (
	ErrNotFound      = errors.New("no encontrado")
	ErrConflict      = errors.New("conflicto")
	ErrUnauthorized  = errors.New("credenciales inválidas")
	ErrForbidden     = errors.New("sin permiso")
	ErrSessionReused = errors.New("sesión reutilizada")
)

// Conflict es un ErrConflict con un mensaje apto para el usuario.
type Conflict struct{ Message string }

func (c *Conflict) Error() string { return c.Message }
func (c *Conflict) Unwrap() error { return ErrConflict }
