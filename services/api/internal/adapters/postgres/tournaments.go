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

// Orgs implementa app.Orgs.
type Orgs struct{ DB *pgxpool.Pool }

func (r Orgs) Create(ctx context.Context, name, slug, ownerID string) (domain.Organization, error) {
	o := domain.Organization{Name: name, Slug: slug, Role: domain.RoleOwner}
	err := pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO organizations (name, slug) VALUES ($1, $2) RETURNING id, created_at`,
			name, slug).Scan(&o.ID, &o.CreatedAt); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO memberships (org_id, user_id, role) VALUES ($1, $2, 'owner')`, o.ID, ownerID)
		return err
	})
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		return o, &app.Conflict{Message: "ya existe una organización con ese nombre"}
	}
	return o, err
}

func (r Orgs) ListForUser(ctx context.Context, userID string) ([]domain.Organization, error) {
	rows, err := r.DB.Query(ctx, `SELECT o.id, o.name, o.slug, m.role, o.created_at FROM organizations o
		JOIN memberships m ON m.org_id=o.id WHERE m.user_id=$1 ORDER BY o.name`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Organization, error) {
		var o domain.Organization
		err := row.Scan(&o.ID, &o.Name, &o.Slug, &o.Role, &o.CreatedAt)
		return o, err
	})
}

func (r Orgs) Role(ctx context.Context, orgID, userID string) (domain.Role, error) {
	var role domain.Role
	err := r.DB.QueryRow(ctx, `SELECT role FROM memberships WHERE org_id=$1 AND user_id=$2`, orgID, userID).Scan(&role)
	return role, notFound(err)
}

// AddMember agrega o cambia el rol de un usuario identificado por su alias.
func (r Orgs) AddMember(ctx context.Context, orgID, handle string, role domain.Role) error {
	tag, err := r.DB.Exec(ctx, `INSERT INTO memberships (org_id, user_id, role)
		SELECT $1, id, $3 FROM users WHERE handle=$2
		ON CONFLICT (org_id, user_id) DO UPDATE SET role=EXCLUDED.role`, orgID, handle, role)
	if err == nil && tag.RowsAffected() == 0 {
		return &domain.ValidationError{Field: "handle", Message: "no hay ningún jugador con ese alias"}
	}
	return err
}

// Tournaments implementa app.Tournaments.
type Tournaments struct{ DB *pgxpool.Pool }

// La cuenta de inscritos llega con el PR de inscripciones; mientras tanto es 0.
const tournamentCols = `t.id, t.org_id, o.name, t.name, t.game, t.format, t.status, t.region, t.rules,
	t.max_players, 0, t.starts_at, t.created_at`

const tournamentFrom = ` FROM tournaments t JOIN organizations o ON o.id=t.org_id `

func scanTournament(row pgx.Row) (domain.Tournament, error) {
	var t domain.Tournament
	err := row.Scan(&t.ID, &t.OrgID, &t.OrgName, &t.Name, &t.Game, &t.Format, &t.Status, &t.Region, &t.Rules,
		&t.MaxPlayers, &t.Registered, &t.StartsAt, &t.CreatedAt)
	return t, notFound(err)
}

func (r Tournaments) Create(ctx context.Context, orgID, createdBy string, in domain.TournamentInput) (domain.Tournament, error) {
	var id string
	if err := r.DB.QueryRow(ctx, `INSERT INTO tournaments (org_id, name, game, format, region, rules, max_players, starts_at, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`, orgID, in.Name, in.Game, in.Format, in.Region, in.Rules,
		in.MaxPlayers, in.StartsAt, createdBy).Scan(&id); err != nil {
		return domain.Tournament{}, err
	}
	return r.Get(ctx, id)
}

func (r Tournaments) Get(ctx context.Context, id string) (domain.Tournament, error) {
	return scanTournament(r.DB.QueryRow(ctx, `SELECT `+tournamentCols+tournamentFrom+`WHERE t.id=$1`, id))
}

func (r Tournaments) Update(ctx context.Context, id string, in domain.TournamentInput) (domain.Tournament, error) {
	if _, err := r.DB.Exec(ctx, `UPDATE tournaments SET name=$2, game=$3, format=$4, region=$5, rules=$6, max_players=$7,
		starts_at=$8, updated_at=now() WHERE id=$1`, id, in.Name, in.Game, in.Format, in.Region, in.Rules, in.MaxPlayers, in.StartsAt); err != nil {
		return domain.Tournament{}, err
	}
	return r.Get(ctx, id)
}

func (r Tournaments) SetStatus(ctx context.Context, id string, from, to domain.Status) (domain.Tournament, error) {
	tag, err := r.DB.Exec(ctx, `UPDATE tournaments SET status=$3, updated_at=now() WHERE id=$1 AND status=$2`, id, from, to)
	if err != nil {
		return domain.Tournament{}, err
	}
	if tag.RowsAffected() == 0 {
		return domain.Tournament{}, app.ErrNotFound
	}
	return r.Get(ctx, id)
}

func (r Tournaments) ListPublic(ctx context.Context, f app.TournamentFilter) ([]domain.Tournament, error) {
	rows, err := r.DB.Query(ctx, `SELECT `+tournamentCols+tournamentFrom+`WHERE t.status <> 'draft'
		AND ($1 = '' OR t.game = $1) AND ($2 = '' OR t.status = $2) AND ($3 = '' OR t.region = $3)
		ORDER BY t.starts_at LIMIT $4`, string(f.Game), string(f.Status), f.Region, f.Limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Tournament, error) { return scanTournament(row) })
}

func (r Tournaments) ListByOrg(ctx context.Context, orgID string) ([]domain.Tournament, error) {
	rows, err := r.DB.Query(ctx, `SELECT `+tournamentCols+tournamentFrom+`WHERE t.org_id=$1 ORDER BY t.starts_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Tournament, error) { return scanTournament(row) })
}
