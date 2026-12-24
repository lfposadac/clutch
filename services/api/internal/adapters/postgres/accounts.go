package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lfposadac/clutch/services/api/internal/app"
	"github.com/lfposadac/clutch/services/api/internal/domain"
)

// Users implementa app.Users.
type Users struct{ DB *pgxpool.Pool }

func (r Users) Create(ctx context.Context, u domain.User, hash string) (domain.User, error) {
	err := r.DB.QueryRow(ctx, `INSERT INTO users (email, handle, password_hash) VALUES ($1, $2, $3)
		RETURNING id, created_at`, u.Email, u.Handle, hash).Scan(&u.ID, &u.CreatedAt)
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		if pe.ConstraintName == "users_handle_key" {
			return u, &app.Conflict{Message: "ese alias ya está en uso"}
		}
		return u, &app.Conflict{Message: "ese correo ya tiene una cuenta"}
	}
	return u, err
}

func (r Users) ByEmail(ctx context.Context, email string) (domain.User, string, error) {
	var u domain.User
	var hash string
	err := r.DB.QueryRow(ctx, `SELECT id, email, handle, created_at, password_hash FROM users WHERE email=$1`, email).
		Scan(&u.ID, &u.Email, &u.Handle, &u.CreatedAt, &hash)
	return u, hash, notFound(err)
}

func (r Users) ByID(ctx context.Context, id string) (domain.User, error) {
	var u domain.User
	err := r.DB.QueryRow(ctx, `SELECT id, email, handle, created_at FROM users WHERE id=$1`, id).
		Scan(&u.ID, &u.Email, &u.Handle, &u.CreatedAt)
	return u, notFound(err)
}

// RefreshTokens implementa app.RefreshTokens.
type RefreshTokens struct{ DB *pgxpool.Pool }

func (r RefreshTokens) Save(ctx context.Context, t app.RefreshToken) error {
	_, err := r.DB.Exec(ctx, `INSERT INTO refresh_tokens (token_hash, user_id, family_id, expires_at) VALUES ($1, $2, $3, $4)`,
		t.Hash, t.UserID, t.FamilyID, t.ExpiresAt)
	return err
}

// Use marca el token como usado de forma atómica: de dos peticiones
// simultáneas con el mismo token, solo una lo consigue.
func (r RefreshTokens) Use(ctx context.Context, hash string, now time.Time) (app.RefreshToken, error) {
	var t app.RefreshToken
	err := r.DB.QueryRow(ctx, `UPDATE refresh_tokens SET used_at=$2
		WHERE token_hash=$1 AND used_at IS NULL AND revoked_at IS NULL
		RETURNING user_id, family_id, expires_at`, hash, now).Scan(&t.UserID, &t.FamilyID, &t.ExpiresAt)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Hash = hash
		return t, err
	}
	// No se pudo usar: o no existe, o ya se usó o revocó (posible robo).
	err = r.DB.QueryRow(ctx, `SELECT user_id, family_id, expires_at FROM refresh_tokens WHERE token_hash=$1`, hash).
		Scan(&t.UserID, &t.FamilyID, &t.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return t, app.ErrNotFound
	}
	if err != nil {
		return t, err
	}
	return t, app.ErrSessionReused
}

func (r RefreshTokens) RevokeFamily(ctx context.Context, familyID string, now time.Time) error {
	_, err := r.DB.Exec(ctx, `UPDATE refresh_tokens SET revoked_at=$2 WHERE family_id=$1 AND revoked_at IS NULL`, familyID, now)
	return err
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return app.ErrNotFound
	}
	return err
}
