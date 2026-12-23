package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lfposadac/clutch/services/api/internal/app"
	"github.com/lfposadac/clutch/services/api/internal/domain"
)

// Webhooks implementa app.WebhookStore y la cola que usa el repartidor.
type Webhooks struct{ DB *pgxpool.Pool }

func (r Webhooks) Create(ctx context.Context, orgID, createdBy string, w domain.Webhook, sealed []byte) (domain.Webhook, error) {
	err := pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		// El bloqueo de la organización evita pasar el límite con altas simultáneas.
		var n int
		if err := tx.QueryRow(ctx, `SELECT 1 FROM organizations WHERE id=$1 FOR UPDATE`, orgID).Scan(&n); err != nil {
			return notFound(err)
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM webhooks WHERE org_id=$1`, orgID).Scan(&n); err != nil {
			return err
		}
		if n >= domain.MaxWebhooksPerOrg {
			return &app.Conflict{Message: "una organización puede tener máximo 10 webhooks"}
		}
		return tx.QueryRow(ctx, `INSERT INTO webhooks (id, org_id, url, events, secret, created_by) VALUES ($1,$2,$3,$4,$5,$6)
			RETURNING created_at`, w.ID, orgID, w.URL, w.Events, sealed, createdBy).Scan(&w.CreatedAt)
	})
	return w, err
}

func (r Webhooks) List(ctx context.Context, orgID string) ([]domain.Webhook, error) {
	rows, err := r.DB.Query(ctx, `SELECT id, url, events, created_at FROM webhooks WHERE org_id=$1 ORDER BY created_at`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Webhook, error) {
		var w domain.Webhook
		err := row.Scan(&w.ID, &w.URL, &w.Events, &w.CreatedAt)
		return w, err
	})
}

func (r Webhooks) Delete(ctx context.Context, orgID, id string) error {
	tag, err := r.DB.Exec(ctx, `DELETE FROM webhooks WHERE org_id=$1 AND id=$2`, orgID, id)
	if err == nil && tag.RowsAffected() == 0 {
		return app.ErrNotFound
	}
	return err
}

func (r Webhooks) Deliveries(ctx context.Context, orgID, id string, limit int) ([]domain.Delivery, error) {
	var one int
	if err := r.DB.QueryRow(ctx, `SELECT 1 FROM webhooks WHERE org_id=$1 AND id=$2`, orgID, id).Scan(&one); err != nil {
		return nil, notFound(err)
	}
	rows, err := r.DB.Query(ctx, `SELECT id, event_id, event_type, status, attempts, last_status, last_error,
		next_attempt_at, delivered_at, created_at FROM webhook_deliveries WHERE webhook_id=$1
		ORDER BY created_at DESC, id LIMIT $2`, id, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Delivery, error) {
		var d domain.Delivery
		err := row.Scan(&d.ID, &d.EventID, &d.EventType, &d.Status, &d.Attempts, &d.LastStatus, &d.LastError,
			&d.NextAttemptAt, &d.DeliveredAt, &d.CreatedAt)
		return d, err
	})
}

// enqueue guarda el evento para cada webhook de la organización suscrito a
// él, dentro de la transacción del cambio (outbox): si el cambio se revierte,
// el evento tampoco existe.
func enqueue(ctx context.Context, tx pgx.Tx, orgID, eventType string, data any) error {
	id := NewID()
	payload, err := json.Marshal(map[string]any{"id": id, "type": eventType,
		"created_at": time.Now().UTC().Format(time.RFC3339Nano), "data": data})
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO webhook_deliveries (webhook_id, event_id, event_type, payload)
		SELECT id, $2, $3, $4 FROM webhooks WHERE org_id=$1 AND $3 = ANY(events)`, orgID, id, eventType, payload)
	return err
}

// Pending es una entrega reclamada por el repartidor.
type Pending struct {
	ID, WebhookID, URL, EventID, EventType string
	Secret                                 []byte // cifrado
	Payload                                []byte
	Attempts                               int
}

// Claim reserva hasta n entregas vencidas por `lease` (si el proceso muere a
// mitad, vuelven a estar disponibles al vencer). SKIP LOCKED deja que varias
// instancias repartan sin pisarse.
func (r Webhooks) Claim(ctx context.Context, n int, lease time.Duration) ([]Pending, error) {
	rows, err := r.DB.Query(ctx, `UPDATE webhook_deliveries d
		SET next_attempt_at = now() + make_interval(secs => $2), attempts = d.attempts + 1
		FROM webhooks w
		WHERE w.id = d.webhook_id AND d.id IN (
			SELECT id FROM webhook_deliveries WHERE status = 'pending' AND next_attempt_at <= now()
			ORDER BY next_attempt_at, created_at LIMIT $1 FOR UPDATE SKIP LOCKED)
		RETURNING d.id, d.webhook_id, w.url, d.event_id, d.event_type, w.secret, d.payload, d.attempts`,
		n, lease.Seconds())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Pending, error) {
		var p Pending
		err := row.Scan(&p.ID, &p.WebhookID, &p.URL, &p.EventID, &p.EventType, &p.Secret, &p.Payload, &p.Attempts)
		return p, err
	})
}

// Delivered marca una entrega como entregada.
func (r Webhooks) Delivered(ctx context.Context, id string, status int) error {
	_, err := r.DB.Exec(ctx, `UPDATE webhook_deliveries SET status='delivered', last_status=$2, last_error=NULL,
		delivered_at=now() WHERE id=$1`, id, status)
	return err
}

// Retry agenda otro intento; con retryAt cero la entrega queda fallida.
func (r Webhooks) Retry(ctx context.Context, id string, status int, msg string, retryAt time.Time) error {
	var code any
	if status > 0 {
		code = status
	}
	if retryAt.IsZero() {
		_, err := r.DB.Exec(ctx, `UPDATE webhook_deliveries SET status='failed', last_status=$2, last_error=$3 WHERE id=$1`, id, code, msg)
		return err
	}
	_, err := r.DB.Exec(ctx, `UPDATE webhook_deliveries SET last_status=$2, last_error=$3, next_attempt_at=$4 WHERE id=$1`,
		id, code, msg, retryAt)
	return err
}
