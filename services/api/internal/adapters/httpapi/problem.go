package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

// Problem es un error en formato RFC 9457 (application/problem+json).
type Problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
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

// fail traduce un error a su respuesta; los inesperados no filtran detalles.
func fail(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	var e *Error
	if errors.As(err, &e) {
		writeProblem(w, r, e.Status, e.Title, e.Detail)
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
