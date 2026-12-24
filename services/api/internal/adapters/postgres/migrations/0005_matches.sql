-- Partidas de cada torneo, tal como las arma el motor. `seq` es el orden de
-- juego: los orígenes de cada cupo van antes que la partida que los usa.
CREATE TABLE matches (
    id              uuid PRIMARY KEY,
    tournament_id   uuid NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    seq             int  NOT NULL,
    code            text NOT NULL,
    stage           text NOT NULL,
    round           int  NOT NULL,
    position        int  NOT NULL,
    bye             boolean NOT NULL DEFAULT false,
    void            boolean NOT NULL DEFAULT false,
    slot_a          uuid REFERENCES users(id) ON DELETE SET NULL,
    slot_b          uuid REFERENCES users(id) ON DELETE SET NULL,
    slot_a_empty    boolean NOT NULL DEFAULT false,
    slot_b_empty    boolean NOT NULL DEFAULT false,
    winner_to_code  text,
    winner_to_slot  int CHECK (winner_to_slot IN (0, 1)),
    loser_to_code   text,
    loser_to_slot   int CHECK (loser_to_slot IN (0, 1)),
    status          text NOT NULL CHECK (status IN ('pending', 'ready', 'reported', 'disputed', 'completed', 'void')),
    score_a         int CHECK (score_a BETWEEN 0 AND 999),
    score_b         int CHECK (score_b BETWEEN 0 AND 999),
    winner_id       uuid REFERENCES users(id) ON DELETE SET NULL,
    -- Reporte de cada jugador (A y B), con el marcador en orden A-B.
    report_a        int[] CHECK (report_a IS NULL OR cardinality(report_a) = 2),
    report_b        int[] CHECK (report_b IS NULL OR cardinality(report_b) = 2),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tournament_id, code),
    UNIQUE (tournament_id, seq)
);
CREATE INDEX matches_slot_a_idx ON matches (slot_a);
CREATE INDEX matches_slot_b_idx ON matches (slot_b);
