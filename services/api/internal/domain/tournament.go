package domain

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Role es el papel de un usuario dentro de una organización.
type Role string

const (
	RoleOwner Role = "owner"
	RoleAdmin Role = "admin"
	RoleStaff Role = "staff"
)

// Can dice si el rol alcanza para una acción que exige al menos min.
func (r Role) Can(min Role) bool {
	rank := map[Role]int{RoleStaff: 1, RoleAdmin: 2, RoleOwner: 3}
	return rank[r] >= rank[min] && rank[r] > 0
}

func ValidRole(r Role) bool { return r == RoleOwner || r == RoleAdmin || r == RoleStaff }

type Organization struct {
	ID, Name, Slug string
	Role           Role // de quien consulta
	CreatedAt      time.Time
}

var slugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Slugify convierte un nombre en un identificador para URLs.
func Slugify(name string) string {
	repl := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
	s := repl.Replace(strings.ToLower(strings.TrimSpace(name)))
	var b strings.Builder
	dash := false
	for _, c := range s {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			b.WriteRune(c)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func ValidateOrgName(name string) error {
	n := utf8.RuneCountInString(strings.TrimSpace(name))
	if n < 3 || n > 60 || !slugRe.MatchString(Slugify(name)) {
		return &ValidationError{"name", "el nombre tiene de 3 a 60 caracteres e incluye letras o números"}
	}
	return nil
}

type (
	Game   string
	Format string
	Status string
)

// Juegos con escena amateur en LATAM. "other" cubre el resto.
var Games = []Game{"valorant", "league_of_legends", "counter_strike_2", "dota_2", "free_fire", "fortnite",
	"ea_sports_fc", "rocket_league", "street_fighter_6", "other"}

const (
	SingleElimination Format = "single_elimination"
	DoubleElimination Format = "double_elimination"
	RoundRobin        Format = "round_robin"
)

// Estados del torneo.
const (
	StatusDraft        Status = "draft"        // solo lo ve la organización
	StatusRegistration Status = "registration" // inscripciones abiertas
	StatusCheckIn      Status = "check_in"     // los inscritos confirman que juegan
	StatusInProgress   Status = "in_progress"  // bracket armado, partidas en juego
	StatusCompleted    Status = "completed"
	StatusCancelled    Status = "cancelled"
)

type Tournament struct {
	ID, OrgID, OrgName, Name string
	Game                     Game
	Format                   Format
	Status                   Status
	Region, Rules            string
	MaxPlayers               int
	Registered               int
	StartsAt                 time.Time
	CreatedAt                time.Time
}

type TournamentInput struct {
	Name       string    `json:"name"`
	Game       Game      `json:"game"`
	Format     Format    `json:"format"`
	Region     string    `json:"region"`
	Rules      string    `json:"rules"`
	MaxPlayers int       `json:"max_players"`
	StartsAt   time.Time `json:"starts_at"`
}

// Regiones de LATAM (códigos de país ISO 3166-1) y "latam" para torneos abiertos.
var Regions = []string{"latam", "co", "mx", "ar", "cl", "pe", "ec", "ve", "uy", "py", "bo", "cr", "pa", "gt", "do", "br"}

// Validate revisa los datos de un torneo. now evita torneos en el pasado.
func (in *TournamentInput) Validate(now time.Time) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Rules = strings.TrimSpace(in.Rules)
	in.Region = strings.ToLower(strings.TrimSpace(in.Region))
	var errs []error
	if n := utf8.RuneCountInString(in.Name); n < 3 || n > 80 {
		errs = append(errs, &ValidationError{"name", "el nombre tiene de 3 a 80 caracteres"})
	}
	if !slices.Contains(Games, in.Game) {
		errs = append(errs, &ValidationError{"game", "juego no soportado"})
	}
	min, max := 2, 256
	switch in.Format {
	case SingleElimination:
	case DoubleElimination:
		min = 3
	case RoundRobin:
		max = 32
	default:
		errs = append(errs, &ValidationError{"format", "formato no soportado"})
	}
	if in.MaxPlayers < min || in.MaxPlayers > max {
		errs = append(errs, &ValidationError{"max_players", "cupo fuera del rango del formato"})
	}
	if !slices.Contains(Regions, in.Region) {
		errs = append(errs, &ValidationError{"region", "región no soportada"})
	}
	if utf8.RuneCountInString(in.Rules) > 5000 {
		errs = append(errs, &ValidationError{"rules", "el reglamento tiene máximo 5000 caracteres"})
	}
	if !in.StartsAt.After(now) {
		errs = append(errs, &ValidationError{"starts_at", "la fecha de inicio debe ser futura"})
	}
	return joinValidation(errs)
}

// CanTransition dice si un organizador puede pasar el torneo de from a to a
// mano. El paso a "en juego" solo ocurre al arrancar el torneo, y a
// "terminado" cuando se juega la última partida.
func CanTransition(from, to Status) bool {
	switch to {
	case StatusRegistration:
		return from == StatusDraft || from == StatusCheckIn
	case StatusCheckIn:
		return from == StatusRegistration
	case StatusCancelled:
		return from == StatusDraft || from == StatusRegistration || from == StatusCheckIn
	}
	return false
}

// Editable: después de abrir el check-in, cambiar formato o cupo sería injusto.
func Editable(s Status) bool { return s == StatusDraft || s == StatusRegistration }

// Public: lo que no es borrador lo puede ver cualquiera.
func Public(s Status) bool { return s != StatusDraft }

type validationErrors []error

func (v validationErrors) Error() string   { return v[0].Error() }
func (v validationErrors) Unwrap() []error { return v }

func joinValidation(errs []error) error {
	if len(errs) == 0 {
		return nil
	}
	return validationErrors(errs)
}
