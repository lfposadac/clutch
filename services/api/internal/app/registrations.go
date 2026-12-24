package app

import (
	"context"

	"github.com/lfposadac/clutch/services/api/internal/domain"
)

// Registrations es el puerto de inscripciones. Register corre en una
// transacción que bloquea el torneo: check recibe el torneo y la cantidad de
// inscritos ya bloqueados, así dos inscripciones simultáneas no pasan del cupo.
type Registrations interface {
	Register(ctx context.Context, tournamentID, userID string, check func(domain.Tournament, int) error) error
	Remove(ctx context.Context, tournamentID, userID string, check func(domain.Tournament) error) error
	CheckIn(ctx context.Context, tournamentID, userID string, check func(domain.Tournament) error) error
	List(ctx context.Context, tournamentID string) ([]domain.Registration, error)
}

type Registering struct {
	Organizing    *Organizing
	Registrations Registrations
}

func (r *Registering) Join(ctx context.Context, userID, tournamentID string) error {
	// El torneo tiene que ser visible para quien se inscribe (no un borrador ajeno).
	if _, err := r.Organizing.Tournament(ctx, userID, tournamentID); err != nil {
		return err
	}
	return r.Registrations.Register(ctx, tournamentID, userID, domain.CanRegister)
}

func (r *Registering) Leave(ctx context.Context, userID, tournamentID string) error {
	return r.Registrations.Remove(ctx, tournamentID, userID, func(t domain.Tournament) error { return domain.CanWithdraw(t.Status) })
}

// Kick: la organización saca a un jugador (staff o más).
func (r *Registering) Kick(ctx context.Context, staffID, tournamentID, playerID string) error {
	if _, err := r.Organizing.manage(ctx, staffID, tournamentID); err != nil {
		return err
	}
	return r.Registrations.Remove(ctx, tournamentID, playerID, func(t domain.Tournament) error { return domain.CanWithdraw(t.Status) })
}

func (r *Registering) CheckIn(ctx context.Context, userID, tournamentID string) error {
	return r.Registrations.CheckIn(ctx, tournamentID, userID, func(t domain.Tournament) error { return domain.CanCheckIn(t.Status) })
}

func (r *Registering) List(ctx context.Context, viewerID, tournamentID string) ([]domain.Registration, error) {
	if _, err := r.Organizing.Tournament(ctx, viewerID, tournamentID); err != nil {
		return nil, err
	}
	return r.Registrations.List(ctx, tournamentID)
}
