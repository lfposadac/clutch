package domain

import (
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Tipos de evento que una organización puede recibir por webhook.
const (
	EventTournamentStarted   = "tournament.started"
	EventMatchCompleted      = "match.completed"
	EventTournamentCompleted = "tournament.completed"
)

var EventTypes = []string{EventTournamentStarted, EventMatchCompleted, EventTournamentCompleted}

const MaxWebhooksPerOrg = 10

type Webhook struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Events    []string  `json:"events"`
	CreatedAt time.Time `json:"created_at"`
}

type WebhookInput struct {
	URL    string   `json:"url"`
	Events []string `json:"events"`
}

// blockedPrefixes: destinos que un webhook nunca debe alcanzar (red interna,
// metadatos de la nube, loopback). Se revisan al registrar la URL si es una IP
// literal y, sobre todo, en cada conexión con la IP ya resuelta.
var blockedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // CGNAT
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("169.254.0.0/16"), // link-local y metadatos
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("224.0.0.0/3"), // multicast y reservadas
	netip.MustParsePrefix("::/128"),
	netip.MustParsePrefix("::1/128"),
	netip.MustParsePrefix("64:ff9b::/96"), // NAT64: puede envolver una IPv4 interna
	netip.MustParsePrefix("100::/64"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("fe80::/10"),
	netip.MustParsePrefix("ff00::/8"),
}

// BlockedAddr dice si una IP es un destino prohibido para un webhook.
func BlockedAddr(ip netip.Addr) bool {
	ip = ip.Unmap() // ::ffff:127.0.0.1 es 127.0.0.1
	if !ip.IsValid() {
		return true
	}
	for _, p := range blockedPrefixes {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

func (in *WebhookInput) Validate() error {
	in.URL = strings.TrimSpace(in.URL)
	var errs []error
	add := func(f, m string) { errs = append(errs, &ValidationError{f, m}) }
	if msg := checkWebhookURL(in.URL); msg != "" {
		add("url", msg)
	}
	if len(in.Events) == 0 {
		add("events", "elige al menos un evento")
	}
	seen := map[string]bool{}
	for _, e := range in.Events {
		if !slices.Contains(EventTypes, e) {
			add("events", "evento desconocido: "+e)
		}
		if seen[e] {
			add("events", "evento repetido: "+e)
		}
		seen[e] = true
	}
	slices.Sort(in.Events)
	return joinValidation(errs)
}

func checkWebhookURL(raw string) string {
	if len(raw) > 2048 {
		return "la URL es demasiado larga"
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Opaque != "" {
		return "URL inválida"
	}
	if u.Scheme != "https" {
		return "solo se aceptan URLs https"
	}
	if u.User != nil {
		return "la URL no puede llevar usuario ni contraseña"
	}
	if u.Fragment != "" {
		return "la URL no puede llevar fragmento (#)"
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".internal") ||
		strings.HasSuffix(host, ".local") || !strings.Contains(host, ".") && !strings.Contains(host, ":") {
		return "la URL debe apuntar a un dominio público"
	}
	if ip, err := netip.ParseAddr(host); err == nil && BlockedAddr(ip) {
		return "la URL apunta a una dirección privada o reservada"
	}
	return ""
}

// Datos de cada evento. Solo identificadores y alias públicos: nunca correos.

type EventPlayer struct {
	UserID string `json:"user_id"`
	Handle string `json:"handle"`
}

func TournamentStartedData(t Tournament, matches []*Match) map[string]any {
	players := map[string]bool{}
	for _, m := range matches {
		for _, s := range m.Slots {
			if s.UserID != "" {
				players[s.UserID] = true
			}
		}
	}
	return map[string]any{"tournament_id": t.ID, "name": t.Name, "game": t.Game, "format": t.Format,
		"players": len(players), "matches": len(matches)}
}

func MatchCompletedData(t Tournament, m *Match) map[string]any {
	return map[string]any{"tournament_id": t.ID, "match_id": m.ID, "code": m.Code, "stage": m.Stage, "round": m.Round,
		"players": []EventPlayer{{m.Slots[0].UserID, m.Slots[0].Handle}, {m.Slots[1].UserID, m.Slots[1].Handle}},
		"score":   m.Score, "winner_id": m.WinnerID}
}

func TournamentCompletedData(t Tournament, b *Bracket) map[string]any {
	data := map[string]any{"tournament_id": t.ID, "name": t.Name, "format": t.Format, "champion": nil}
	if id := b.Champion(); id != "" {
		for _, m := range b.Matches {
			for _, s := range m.Slots {
				if s.UserID == id {
					data["champion"] = EventPlayer{id, s.Handle}
				}
			}
		}
	}
	return data
}

type Delivery struct {
	ID            string     `json:"id"`
	EventID       string     `json:"event_id"`
	EventType     string     `json:"event_type"`
	Status        string     `json:"status"`
	Attempts      int        `json:"attempts"`
	LastStatus    *int       `json:"last_status"`
	LastError     *string    `json:"last_error"`
	NextAttemptAt time.Time  `json:"next_attempt_at"`
	DeliveredAt   *time.Time `json:"delivered_at"`
	CreatedAt     time.Time  `json:"created_at"`
}
