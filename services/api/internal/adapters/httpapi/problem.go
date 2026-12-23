package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/lfposadac/clutch/services/api/internal/app"
	"github.com/lfposadac/clutch/services/api/internal/domain"
)

// decode lee JSON estricto: campos desconocidos y basura al final son error.
func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return Errf(http.StatusRequestEntityTooLarge, "Cuerpo demasiado grande", "")
		}
		return Errf(http.StatusBadRequest, "JSON inválido", "Revisa el formato y los nombres de los campos")
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		return Errf(http.StatusBadRequest, "JSON inválido", "Hay contenido después del objeto")
	}
	return nil
}

// Problem es un error en formato RFC 9457 (application/problem+json).
type Problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
	// Errors es una extensión: un error por campo inválido.
	Errors []FieldError `json:"errors,omitempty"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Error es un error de dominio con un mensaje apto para el usuario. Los casos
// de uso lo devuelven; todo lo demás se registra y sale como 500 sin detalles.
type Error struct {
	Status int
	Title  string
	Detail string
}

func (e *Error) Error() string { return e.Title + ": " + e.Detail }

// Errf crea un error de usuario.
func Errf(status int, title, detail string) error {
	return &Error{Status: status, Title: title, Detail: detail}
}

func writeProblem(w http.ResponseWriter, r *http.Request, status int, title, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Problem{Type: "about:blank", Title: title, Status: status, Detail: detail, Instance: RequestID(r.Context())})
}

// fieldErrors junta los errores de validación, también los combinados con errors.Join.
func fieldErrors(err error) []FieldError {
	var out []FieldError
	var walk func(error)
	walk = func(e error) {
		if v, ok := e.(*domain.ValidationError); ok {
			out = append(out, FieldError{v.Field, v.Message})
			return
		}
		switch u := e.(type) {
		case interface{ Unwrap() []error }:
			for _, x := range u.Unwrap() {
				walk(x)
			}
		case interface{ Unwrap() error }:
			walk(u.Unwrap())
		}
	}
	walk(err)
	return out
}

// fail traduce un error a su respuesta; los inesperados no filtran detalles.
func fail(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	var e *Error
	var c *app.Conflict
	var rule *domain.RuleError
	switch {
	case errors.As(err, &e):
		writeProblem(w, r, e.Status, e.Title, e.Detail)
		return
	case len(fieldErrors(err)) > 0:
		fe := fieldErrors(err)
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(Problem{Type: "about:blank", Title: "Datos inválidos", Status: 400,
			Detail: fe[0].Message, Instance: RequestID(r.Context()), Errors: fe})
		return
	case errors.As(err, &c):
		writeProblem(w, r, http.StatusConflict, "Conflicto", c.Message)
		return
	case errors.As(err, &rule):
		writeProblem(w, r, http.StatusConflict, "No permitido ahora", rule.Message)
		return
	case errors.Is(err, app.ErrUnauthorized):
		writeProblem(w, r, http.StatusUnauthorized, "No autorizado", "Credenciales o sesión inválidas")
		return
	case errors.Is(err, app.ErrForbidden):
		writeProblem(w, r, http.StatusForbidden, "Sin permiso", "No tienes permiso para esta acción")
		return
	case errors.Is(err, app.ErrNotFound):
		writeProblem(w, r, http.StatusNotFound, "No encontrado", "")
		return
	}
	log.ErrorContext(r.Context(), "error interno", "err", err, "path", r.URL.Path, "request_id", RequestID(r.Context()))
	writeProblem(w, r, http.StatusInternalServerError, "Error interno", "")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
