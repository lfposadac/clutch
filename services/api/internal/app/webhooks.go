package app

import (
	"context"
	"crypto/rand"
	"encoding/base64"

	"github.com/lfposadac/clutch/services/api/internal/domain"
)

type WebhookStore interface {
	Create(ctx context.Context, orgID, createdBy string, w domain.Webhook, sealedSecret []byte) (domain.Webhook, error)
	List(ctx context.Context, orgID string) ([]domain.Webhook, error)
	Delete(ctx context.Context, orgID, id string) error
	Deliveries(ctx context.Context, orgID, id string, limit int) ([]domain.Delivery, error)
}

type Sealer interface {
	Seal(plain []byte, aad string) []byte
}

type Webhooks struct {
	Organizing *Organizing
	Store      WebhookStore
	Sealer     Sealer
	NewID      func() string
	// AAD debe coincidir con el que usa el repartidor para abrir el secreto.
	AAD func(webhookID string) string
}

// Los webhooks los administran admin y dueño: deciden a dónde salen los datos.
func (w *Webhooks) admin(ctx context.Context, userID, orgID string) error {
	_, err := w.Organizing.role(ctx, orgID, userID, domain.RoleAdmin)
	return err
}

// Create devuelve el secreto de firma una sola vez; después solo se guarda cifrado.
func (w *Webhooks) Create(ctx context.Context, userID, orgID string, in domain.WebhookInput) (domain.Webhook, string, error) {
	if err := w.admin(ctx, userID, orgID); err != nil {
		return domain.Webhook{}, "", err
	}
	if err := in.Validate(); err != nil {
		return domain.Webhook{}, "", err
	}
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	secret := "whsec_" + base64.RawURLEncoding.EncodeToString(raw)
	hook := domain.Webhook{ID: w.NewID(), URL: in.URL, Events: in.Events}
	hook, err := w.Store.Create(ctx, orgID, userID, hook, w.Sealer.Seal([]byte(secret), w.AAD(hook.ID)))
	if err != nil {
		return domain.Webhook{}, "", err
	}
	return hook, secret, nil
}

func (w *Webhooks) List(ctx context.Context, userID, orgID string) ([]domain.Webhook, error) {
	if err := w.admin(ctx, userID, orgID); err != nil {
		return nil, err
	}
	return w.Store.List(ctx, orgID)
}

func (w *Webhooks) Delete(ctx context.Context, userID, orgID, id string) error {
	if err := w.admin(ctx, userID, orgID); err != nil {
		return err
	}
	return w.Store.Delete(ctx, orgID, id)
}

func (w *Webhooks) Deliveries(ctx context.Context, userID, orgID, id string) ([]domain.Delivery, error) {
	if err := w.admin(ctx, userID, orgID); err != nil {
		return nil, err
	}
	return w.Store.Deliveries(ctx, orgID, id, 50)
}
