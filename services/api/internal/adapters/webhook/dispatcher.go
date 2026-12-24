package webhook

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/lfposadac/clutch/services/api/internal/adapters/postgres"
)

// Queue es la parte de la base que usa el repartidor.
type Queue interface {
	Claim(ctx context.Context, n int, lease time.Duration) ([]postgres.Pending, error)
	Delivered(ctx context.Context, id string, status int) error
	Retry(ctx context.Context, id string, status int, msg string, retryAt time.Time) error
}

type Opener interface {
	Open(sealed []byte, aad string) ([]byte, error)
}

// Backoff entre intentos; tras el último la entrega queda fallida (~22 h en total).
var Backoff = []time.Duration{30 * time.Second, 2 * time.Minute, 10 * time.Minute, 30 * time.Minute,
	time.Hour, 3 * time.Hour, 6 * time.Hour, 12 * time.Hour}

type Dispatcher struct {
	Queue  Queue
	Secret Opener
	Client *http.Client
	Log    *slog.Logger
	Now    func() time.Time
	// Batch: entregas por vuelta; Lease: cuánto queda reservada cada una.
	Batch int
	Lease time.Duration
}

// SecretAAD ata el secreto cifrado a su webhook.
func SecretAAD(webhookID string) string { return "webhook-secret:" + webhookID }

// Run reparte cada `every` hasta que se cancele el contexto.
func (d *Dispatcher) Run(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if _, err := d.RunOnce(ctx); err != nil && ctx.Err() == nil {
			d.Log.Error("webhooks: no se pudo reclamar la cola", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// RunOnce entrega lo vencido y devuelve cuántas entregas intentó.
func (d *Dispatcher) RunOnce(ctx context.Context) (int, error) {
	batch, lease := d.Batch, d.Lease
	if batch == 0 {
		batch = 20
	}
	if lease == 0 {
		lease = time.Minute
	}
	ps, err := d.Queue.Claim(ctx, batch, lease)
	if err != nil {
		return 0, err
	}
	for _, p := range ps {
		d.deliver(ctx, p)
	}
	return len(ps), nil
}

func (d *Dispatcher) deliver(ctx context.Context, p postgres.Pending) {
	status, err := d.send(ctx, p)
	if err == nil {
		if err := d.Queue.Delivered(ctx, p.ID, status); err != nil {
			d.Log.Error("webhooks: no se pudo marcar la entrega", "delivery", p.ID, "err", err)
		}
		return
	}
	var retryAt time.Time
	if p.Attempts <= len(Backoff) {
		retryAt = d.Now().Add(Backoff[p.Attempts-1])
	}
	// Se registra el webhook y el error, nunca la URL completa (puede llevar tokens).
	d.Log.Warn("webhooks: entrega fallida", "webhook", p.WebhookID, "delivery", p.ID, "attempt", p.Attempts, "err", err)
	if err := d.Queue.Retry(ctx, p.ID, status, truncate(err.Error(), 300), retryAt); err != nil {
		d.Log.Error("webhooks: no se pudo agendar el reintento", "delivery", p.ID, "err", err)
	}
}

func (d *Dispatcher) send(ctx context.Context, p postgres.Pending) (int, error) {
	secret, err := d.Secret.Open(p.Secret, SecretAAD(p.WebhookID))
	if err != nil {
		return 0, errors.New("no se pudo leer el secreto del webhook")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.URL, bytes.NewReader(p.Payload))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Clutch-Webhooks/1")
	req.Header.Set("Clutch-Event", p.EventType)
	req.Header.Set("Clutch-Event-Id", p.EventID)
	req.Header.Set("Clutch-Delivery", p.ID)
	req.Header.Set(SignatureHeader, Sign(secret, d.Now(), p.Payload))
	res, err := d.Client.Do(req)
	if err != nil {
		if errors.Is(err, ErrBlocked) {
			return 0, ErrBlocked
		}
		return 0, fmt.Errorf("sin respuesta: %w", err)
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 64<<10))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return res.StatusCode, fmt.Errorf("respuesta HTTP %d", res.StatusCode)
	}
	return res.StatusCode, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
