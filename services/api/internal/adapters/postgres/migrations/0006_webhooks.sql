-- Webhooks por organización y su bandeja de salida (outbox). Las entregas se
-- crean en la misma transacción que el cambio que las origina.
CREATE TABLE webhooks (
    id          uuid PRIMARY KEY,
    org_id      uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    url         text NOT NULL CHECK (url LIKE 'https://%' AND length(url) <= 2048),
    events      text[] NOT NULL CHECK (cardinality(events) > 0),
    -- Secreto de firma cifrado con AES-256-GCM (WEBHOOK_KEY), atado al id.
    secret      bytea NOT NULL,
    created_by  uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX webhooks_org_idx ON webhooks (org_id);

CREATE TABLE webhook_deliveries (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    webhook_id      uuid NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
    -- El mismo evento tiene el mismo id en todas sus entregas y reintentos:
    -- el receptor lo usa para no procesarlo dos veces.
    event_id        uuid NOT NULL,
    event_type      text NOT NULL,
    payload         json NOT NULL, -- json (no jsonb): se guarda y se firma tal cual
    status          text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'delivered', 'failed')),
    attempts        int NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    last_status     int,
    last_error      text,
    delivered_at    timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (webhook_id, event_id)
);
CREATE INDEX webhook_deliveries_due_idx ON webhook_deliveries (next_attempt_at) WHERE status = 'pending';
CREATE INDEX webhook_deliveries_webhook_idx ON webhook_deliveries (webhook_id, created_at DESC);
