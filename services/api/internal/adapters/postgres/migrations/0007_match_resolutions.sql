-- Bitácora de resoluciones: quién de la organización fijó el resultado de una
-- partida y cuándo (disputas o jugadores que no reportaron).
ALTER TABLE matches
    ADD COLUMN resolved_by uuid REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN resolved_at timestamptz,
    ADD CONSTRAINT matches_resolution_completed CHECK (resolved_at IS NULL OR status = 'completed');
CREATE INDEX matches_resolved_by_idx ON matches (resolved_by) WHERE resolved_by IS NOT NULL;
