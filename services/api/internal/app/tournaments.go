package app

import (
	"context"
	"errors"
	"time"

	"github.com/lfposadac/clutch/services/api/internal/domain"
)

// Puertos de organizaciones y torneos.
type (
	Orgs interface {
		Create(ctx context.Context, name, slug, ownerID string) (domain.Organization, error)
		ListForUser(ctx context.Context, userID string) ([]domain.Organization, error)
		// Role devuelve ErrNotFound si el usuario no pertenece a la organización.
		Role(ctx context.Context, orgID, userID string) (domain.Role, error)
		AddMember(ctx context.Context, orgID, handle string, role domain.Role) error
	}
	Tournaments interface {
		Create(ctx context.Context, orgID, createdBy string, in domain.TournamentInput) (domain.Tournament, error)
		Get(ctx context.Context, id string) (domain.Tournament, error)
		Update(ctx context.Context, id string, in domain.TournamentInput) (domain.Tournament, error)
		// SetStatus cambia el estado solo si sigue siendo from (sin carreras).
		SetStatus(ctx context.Context, id string, from, to domain.Status) (domain.Tournament, error)
		ListPublic(ctx context.Context, f TournamentFilter) ([]domain.Tournament, error)
		ListByOrg(ctx context.Context, orgID string) ([]domain.Tournament, error)
	}
)

type TournamentFilter struct {
	Game   domain.Game
	Status domain.Status
	Region string
	Limit  int
}

// Organizing reúne los casos de uso de organizaciones y torneos. Toda acción
// sobre datos de una organización pasa por role(): quien no es miembro recibe
// "no encontrado" (no se revela que existe) y quien no alcanza, "sin permiso".
type Organizing struct {
	Orgs        Orgs
	Tournaments Tournaments
	Now         func() time.Time
}

func (o *Organizing) role(ctx context.Context, orgID, userID string, min domain.Role) (domain.Role, error) {
	r, err := o.Orgs.Role(ctx, orgID, userID)
	if err != nil {
		return "", err
	}
	if !r.Can(min) {
		return r, ErrForbidden
	}
	return r, nil
}

func (o *Organizing) CreateOrg(ctx context.Context, userID, name string) (domain.Organization, error) {
	if err := domain.ValidateOrgName(name); err != nil {
		return domain.Organization{}, err
	}
	return o.Orgs.Create(ctx, name, domain.Slugify(name), userID)
}

func (o *Organizing) MyOrgs(ctx context.Context, userID string) ([]domain.Organization, error) {
	return o.Orgs.ListForUser(ctx, userID)
}

// AddMember: admin o dueño. Solo un dueño nombra a otro dueño.
func (o *Organizing) AddMember(ctx context.Context, userID, orgID, handle string, role domain.Role) error {
	if !domain.ValidRole(role) {
		return &domain.ValidationError{Field: "role", Message: "rol inválido"}
	}
	mine, err := o.role(ctx, orgID, userID, domain.RoleAdmin)
	if err != nil {
		return err
	}
	if role == domain.RoleOwner && mine != domain.RoleOwner {
		return ErrForbidden
	}
	return o.Orgs.AddMember(ctx, orgID, handle, role)
}

func (o *Organizing) CreateTournament(ctx context.Context, userID, orgID string, in domain.TournamentInput) (domain.Tournament, error) {
	if _, err := o.role(ctx, orgID, userID, domain.RoleStaff); err != nil {
		return domain.Tournament{}, err
	}
	if err := in.Validate(o.Now()); err != nil {
		return domain.Tournament{}, err
	}
	return o.Tournaments.Create(ctx, orgID, userID, in)
}

// Tournament: los borradores solo los ve la organización. viewerID puede ser "".
func (o *Organizing) Tournament(ctx context.Context, viewerID, id string) (domain.Tournament, error) {
	t, err := o.Tournaments.Get(ctx, id)
	if err != nil || domain.Public(t.Status) {
		return t, err
	}
	if viewerID == "" {
		return domain.Tournament{}, ErrNotFound
	}
	if _, err := o.Orgs.Role(ctx, t.OrgID, viewerID); err != nil {
		return domain.Tournament{}, ErrNotFound
	}
	return t, nil
}

// manage carga un torneo verificando que quien actúa sea staff o más de su organización.
func (o *Organizing) manage(ctx context.Context, userID, id string) (domain.Tournament, error) {
	t, err := o.Tournaments.Get(ctx, id)
	if err != nil {
		return t, err
	}
	if _, err := o.role(ctx, t.OrgID, userID, domain.RoleStaff); err != nil {
		return t, err
	}
	return t, nil
}

func (o *Organizing) UpdateTournament(ctx context.Context, userID, id string, in domain.TournamentInput) (domain.Tournament, error) {
	t, err := o.manage(ctx, userID, id)
	if err != nil {
		return t, err
	}
	if !domain.Editable(t.Status) {
		return t, &Conflict{Message: "después de abrir el check-in el torneo ya no se edita"}
	}
	if err := in.Validate(o.Now()); err != nil {
		return t, err
	}
	if in.MaxPlayers < t.Registered {
		return t, &Conflict{Message: "el cupo no puede quedar por debajo de los inscritos"}
	}
	return o.Tournaments.Update(ctx, id, in)
}

func (o *Organizing) ChangeStatus(ctx context.Context, userID, id string, to domain.Status) (domain.Tournament, error) {
	t, err := o.manage(ctx, userID, id)
	if err != nil {
		return t, err
	}
	if !domain.CanTransition(t.Status, to) {
		return t, &Conflict{Message: "ese cambio de estado no está permitido"}
	}
	t, err = o.Tournaments.SetStatus(ctx, id, t.Status, to)
	if errors.Is(err, ErrNotFound) {
		return t, &Conflict{Message: "el torneo cambió mientras tanto; recarga e intenta de nuevo"}
	}
	return t, err
}

func (o *Organizing) PublicTournaments(ctx context.Context, f TournamentFilter) ([]domain.Tournament, error) {
	if f.Status == domain.StatusDraft {
		return []domain.Tournament{}, nil
	}
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 50
	}
	return o.Tournaments.ListPublic(ctx, f)
}

func (o *Organizing) OrgTournaments(ctx context.Context, userID, orgID string) ([]domain.Tournament, error) {
	if _, err := o.role(ctx, orgID, userID, domain.RoleStaff); err != nil {
		return nil, err
	}
	return o.Tournaments.ListByOrg(ctx, orgID)
}
