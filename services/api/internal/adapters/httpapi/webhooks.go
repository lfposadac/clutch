package httpapi

import (
	"net/http"

	"github.com/lfposadac/clutch/services/api/internal/domain"
)

func (s *server) createWebhook(w http.ResponseWriter, r *http.Request) {
	org, err := pathID(r, "org")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	var in domain.WebhookInput
	if err := decode(r, &in); err != nil {
		fail(w, r, s.log, err)
		return
	}
	hook, secret, err := s.hooks.Create(r.Context(), UserID(r.Context()), org, in)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, struct {
		domain.Webhook
		Secret string `json:"secret"`
	}{hook, secret})
}

func (s *server) listWebhooks(w http.ResponseWriter, r *http.Request) {
	org, err := pathID(r, "org")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	hooks, err := s.hooks.List(r.Context(), UserID(r.Context()), org)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, hooks)
}

func (s *server) deleteWebhook(w http.ResponseWriter, r *http.Request) {
	org, err := pathID(r, "org")
	if err == nil {
		var hook string
		if hook, err = pathID(r, "webhook"); err == nil {
			err = s.hooks.Delete(r.Context(), UserID(r.Context()), org, hook)
		}
	}
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) webhookDeliveries(w http.ResponseWriter, r *http.Request) {
	org, err := pathID(r, "org")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	hook, err := pathID(r, "webhook")
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	ds, err := s.hooks.Deliveries(r.Context(), UserID(r.Context()), org, hook)
	if err != nil {
		fail(w, r, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, ds)
}
