-- Organizaciones, sus miembros y sus torneos.
CREATE TABLE organizations (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name        text NOT NULL,
    slug        text NOT NULL UNIQUE,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE memberships (
    org_id      uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role        text NOT NULL CHECK (role IN ('owner', 'admin', 'staff')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, user_id)
);
CREATE INDEX memberships_user_idx ON memberships (user_id);

CREATE TABLE tournaments (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name         text NOT NULL,
    game         text NOT NULL,
    format       text NOT NULL CHECK (format IN ('single_elimination', 'double_elimination', 'round_robin')),
    status       text NOT NULL DEFAULT 'draft'
                 CHECK (status IN ('draft', 'registration', 'check_in', 'in_progress', 'completed', 'cancelled')),
    region       text NOT NULL,
    rules        text NOT NULL DEFAULT '',
    max_players  int  NOT NULL CHECK (max_players BETWEEN 2 AND 256),
    starts_at    timestamptz NOT NULL,
    created_by   uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX tournaments_org_idx ON tournaments (org_id, starts_at DESC);
-- Listado público: por estado y fecha, sin borradores.
CREATE INDEX tournaments_public_idx ON tournaments (status, starts_at) WHERE status <> 'draft';
