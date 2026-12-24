-- Inscripciones. La semilla se fija al arrancar el torneo.
CREATE TABLE registrations (
    tournament_id  uuid NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    user_id        uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    seed           int,
    checked_in_at  timestamptz,
    created_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tournament_id, user_id)
);
CREATE INDEX registrations_user_idx ON registrations (user_id);
