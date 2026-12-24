package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lfposadac/clutch/services/api/internal/app"
	"github.com/lfposadac/clutch/services/api/internal/domain"
)

// Registrations implementa app.Registrations.
type Registrations struct{ DB *pgxpool.Pool }

// lockTournament bloquea el torneo para el resto de la transacción.
func lockTournament(ctx context.Context, tx pgx.Tx, id string) (domain.Tournament, error) {
	if _, err := tx.Exec(ctx, `SELECT 1 FROM tournaments WHERE id=$1 FOR UPDATE`, id); err != nil {
		return domain.Tournament{}, err
	}
	return scanTournament(tx.QueryRow(ctx, `SELECT `+tournamentCols+tournamentFrom+`WHERE t.id=$1`, id))
}

func (r Registrations) Register(ctx context.Context, tid, uid string, check func(domain.Tournament, int) error) error {
	err := pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		t, err := lockTournament(ctx, tx, tid)
		if err != nil {
			return err
		}
		if err := check(t, t.Registered); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO registrations (tournament_id, user_id) VALUES ($1, $2)`, tid, uid)
		return err
	})
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		return &app.Conflict{Message: "ya estás inscrito en este torneo"}
	}
	return err
}

func (r Registrations) Remove(ctx context.Context, tid, uid string, check func(domain.Tournament) error) error {
	return pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		t, err := lockTournament(ctx, tx, tid)
		if err != nil {
			return err
		}
		if err := check(t); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM registrations WHERE tournament_id=$1 AND user_id=$2`, tid, uid)
		if err == nil && tag.RowsAffected() == 0 {
			return app.ErrNotFound
		}
		return err
	})
}

func (r Registrations) CheckIn(ctx context.Context, tid, uid string, check func(domain.Tournament) error) error {
	return pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		t, err := lockTournament(ctx, tx, tid)
		if err != nil {
			return err
		}
		if err := check(t); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE registrations SET checked_in_at=COALESCE(checked_in_at, now())
			WHERE tournament_id=$1 AND user_id=$2`, tid, uid)
		if err == nil && tag.RowsAffected() == 0 {
			return &domain.RuleError{Message: "no estás inscrito en este torneo"}
		}
		return err
	})
}

func (r Registrations) List(ctx context.Context, tid string) ([]domain.Registration, error) {
	rows, err := r.DB.Query(ctx, `SELECT r.user_id, u.handle, r.checked_in_at IS NOT NULL, r.created_at
		FROM registrations r JOIN users u ON u.id=r.user_id WHERE r.tournament_id=$1 ORDER BY r.created_at`, tid)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Registration, error) {
		var x domain.Registration
		err := row.Scan(&x.UserID, &x.Handle, &x.CheckedIn, &x.RegisteredAt)
		return x, err
	})
}
