package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lfposadac/clutch/services/api/internal/app"
	"github.com/lfposadac/clutch/services/api/internal/domain"
)

// Brackets implementa app.Brackets.
type Brackets struct{ DB *pgxpool.Pool }

const matchCols = `m.id, m.code, m.stage, m.round, m.position, m.bye, m.void,
	COALESCE(m.slot_a::text, ''), COALESCE(ua.handle::text, ''), m.slot_a_empty,
	COALESCE(m.slot_b::text, ''), COALESCE(ub.handle::text, ''), m.slot_b_empty,
	m.winner_to_code, m.winner_to_slot, m.loser_to_code, m.loser_to_slot,
	m.status, m.score_a, m.score_b, COALESCE(m.winner_id::text, ''), m.report_a, m.report_b,
	COALESCE(m.resolved_by::text, ''), COALESCE(ur.handle::text, ''), m.resolved_at`

const matchFrom = ` FROM matches m LEFT JOIN users ua ON ua.id=m.slot_a LEFT JOIN users ub ON ub.id=m.slot_b
	LEFT JOIN users ur ON ur.id=m.resolved_by `

func scanMatch(row pgx.Row) (*domain.Match, error) {
	m := &domain.Match{}
	var wCode, lCode *string
	var wSlot, lSlot, sa, sb *int
	var ra, rb []int
	err := row.Scan(&m.ID, &m.Code, &m.Stage, &m.Round, &m.Position, &m.Bye, &m.Void,
		&m.Slots[0].UserID, &m.Slots[0].Handle, &m.Slots[0].Empty, &m.Slots[1].UserID, &m.Slots[1].Handle, &m.Slots[1].Empty,
		&wCode, &wSlot, &lCode, &lSlot, &m.Status, &sa, &sb, &m.WinnerID, &ra, &rb,
		&m.ResolvedBy, &m.ResolvedByHandle, &m.ResolvedAt)
	if err != nil {
		return nil, err
	}
	if wCode != nil && wSlot != nil {
		m.WinnerTo = &domain.MatchLink{Code: *wCode, Slot: *wSlot}
	}
	if lCode != nil && lSlot != nil {
		m.LoserTo = &domain.MatchLink{Code: *lCode, Slot: *lSlot}
	}
	if sa != nil && sb != nil {
		m.Score = &domain.Score{A: *sa, B: *sb}
	}
	for i, r := range [][]int{ra, rb} {
		if len(r) == 2 {
			m.Reports[i] = &domain.Score{A: r[0], B: r[1]}
		}
	}
	return m, nil
}

func loadMatches(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, tid string) ([]*domain.Match, error) {
	rows, err := q.Query(ctx, `SELECT `+matchCols+matchFrom+`WHERE m.tournament_id=$1 ORDER BY m.seq`, tid)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*domain.Match, error) { return scanMatch(row) })
}

func nullUUID(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func linkCols(l *domain.MatchLink) (any, any) {
	if l == nil {
		return nil, nil
	}
	return l.Code, l.Slot
}

func report(s *domain.Score) any {
	if s == nil {
		return nil
	}
	return []int{s.A, s.B}
}

func scoreCols(s *domain.Score) (any, any) {
	if s == nil {
		return nil, nil
	}
	return s.A, s.B
}

func (r Brackets) Start(ctx context.Context, tid string,
	build func(domain.Tournament, []domain.Registration) ([]*domain.Match, map[string]int, error)) (domain.Tournament, error) {
	err := pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		t, err := lockTournament(ctx, tx, tid)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT user_id, checked_in_at IS NOT NULL FROM registrations WHERE tournament_id=$1 ORDER BY created_at`, tid)
		if err != nil {
			return err
		}
		regs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Registration, error) {
			var x domain.Registration
			err := row.Scan(&x.UserID, &x.CheckedIn)
			return x, err
		})
		if err != nil {
			return err
		}
		matches, seeds, err := build(t, regs)
		if err != nil {
			return err
		}
		batch := &pgx.Batch{}
		for i, m := range matches {
			wc, ws := linkCols(m.WinnerTo)
			lc, ls := linkCols(m.LoserTo)
			sa, sb := scoreCols(m.Score)
			batch.Queue(`INSERT INTO matches (id, tournament_id, seq, code, stage, round, position, bye, void,
				slot_a, slot_b, slot_a_empty, slot_b_empty, winner_to_code, winner_to_slot, loser_to_code, loser_to_slot,
				status, score_a, score_b, winner_id) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)`,
				m.ID, tid, i, m.Code, m.Stage, m.Round, m.Position, m.Bye, m.Void,
				nullUUID(m.Slots[0].UserID), nullUUID(m.Slots[1].UserID), m.Slots[0].Empty, m.Slots[1].Empty,
				wc, ws, lc, ls, m.Status, sa, sb, nullUUID(m.WinnerID))
		}
		for uid, seed := range seeds {
			batch.Queue(`UPDATE registrations SET seed=$3 WHERE tournament_id=$1 AND user_id=$2`, tid, uid, seed)
		}
		batch.Queue(`UPDATE tournaments SET status='in_progress', updated_at=now() WHERE id=$1`, tid)
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return err
		}
		return enqueue(ctx, tx, t.OrgID, domain.EventTournamentStarted, domain.TournamentStartedData(t, matches))
	})
	if err != nil {
		return domain.Tournament{}, err
	}
	return Tournaments(r).Get(ctx, tid)
}

func (r Brackets) Play(ctx context.Context, matchID string, fn func(domain.Tournament, *domain.Bracket, *domain.Match) error) (domain.Tournament, error) {
	var t domain.Tournament
	err := pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		var tid string
		if err := tx.QueryRow(ctx, `SELECT tournament_id FROM matches WHERE id=$1`, matchID).Scan(&tid); err != nil {
			return notFound(err)
		}
		var err error
		if t, err = lockTournament(ctx, tx, tid); err != nil {
			return err
		}
		matches, err := loadMatches(ctx, tx, tid)
		if err != nil {
			return err
		}
		b, err := domain.NewBracket(t.Format, matches)
		if err != nil {
			return err
		}
		var target *domain.Match
		for _, m := range matches {
			if m.ID == matchID {
				target = m
			}
		}
		if err := fn(t, b, target); err != nil {
			return err
		}
		batch := &pgx.Batch{}
		for _, m := range matches {
			if !m.Dirty {
				continue
			}
			sa, sb := scoreCols(m.Score)
			batch.Queue(`UPDATE matches SET slot_a=$2, slot_b=$3, status=$4, score_a=$5, score_b=$6, winner_id=$7,
				report_a=$8, report_b=$9, resolved_by=$10, resolved_at=$11, updated_at=now() WHERE id=$1`, m.ID,
				nullUUID(m.Slots[0].UserID), nullUUID(m.Slots[1].UserID), m.Status, sa, sb, nullUUID(m.WinnerID),
				report(m.Reports[0]), report(m.Reports[1]), nullUUID(m.ResolvedBy), m.ResolvedAt)
		}
		finished := b.Done() && t.Status == domain.StatusInProgress
		if finished {
			batch.Queue(`UPDATE tournaments SET status='completed', updated_at=now() WHERE id=$1`, tid)
			t.Status = domain.StatusCompleted
		}
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return err
		}
		// Una resolución nueva trae solo el ID de quien resolvió; la respuesta
		// muestra también su alias.
		for _, m := range matches {
			if m.Dirty && m.ResolvedBy != "" && m.ResolvedByHandle == "" {
				if err := tx.QueryRow(ctx, `SELECT handle FROM users WHERE id=$1`, m.ResolvedBy).Scan(&m.ResolvedByHandle); err != nil {
					return err
				}
			}
		}
		byID := map[string]*domain.Match{}
		for _, m := range matches {
			byID[m.ID] = m
		}
		for _, ev := range b.Events {
			// Los byes que se cierran solos no son partidas jugadas: no se publican.
			if m := byID[ev.MatchID]; m != nil && m.Score != nil {
				if err := enqueue(ctx, tx, t.OrgID, domain.EventMatchCompleted, domain.MatchCompletedData(t, m)); err != nil {
					return err
				}
			}
		}
		if finished {
			return enqueue(ctx, tx, t.OrgID, domain.EventTournamentCompleted, domain.TournamentCompletedData(t, b))
		}
		return nil
	})
	return t, err
}

func (r Brackets) List(ctx context.Context, tid string) ([]*domain.Match, error) {
	return loadMatches(ctx, r.DB, tid)
}

func (r Brackets) Seeds(ctx context.Context, tid string) ([]app.Seeded, error) {
	rows, err := r.DB.Query(ctx, `SELECT user_id, seed FROM registrations WHERE tournament_id=$1 AND seed IS NOT NULL ORDER BY seed`, tid)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.Seeded, error) {
		var s app.Seeded
		err := row.Scan(&s.UserID, &s.Seed)
		return s, err
	})
}
