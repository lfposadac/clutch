// Package config lee la configuración del entorno y la valida al arrancar:
// un servidor mal configurado no debe llegar a recibir tráfico.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

type Config struct {
	Addr        string
	DatabaseURL string
	EngineURL   string
	EngineToken string
	CORSOrigins []string
	Production  bool
	// ShutdownTimeout es cuánto se espera a que terminen las peticiones en curso.
	ShutdownTimeout time.Duration
	// JWTPrivateKey: semilla Ed25519 en base64. Vacía solo en desarrollo.
	JWTPrivateKey string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
	// WebhookKey: clave AES-256 en base64 para cifrar los secretos de webhooks.
	WebhookKey string
	// WebhookAllowPrivate deja entregar a direcciones privadas. Solo desarrollo
	// (por ejemplo, un receptor en docker compose); prohibido en producción.
	WebhookAllowPrivate bool
}

func Load() (Config, error) {
	c := Config{
		Addr:            env("ADDR", ":"+env("PORT", "8080")),
		DatabaseURL:     env("DATABASE_URL", "postgres://clutch:clutch@localhost:5432/clutch?sslmode=disable"),
		EngineURL:       strings.TrimRight(env("ENGINE_URL", "http://localhost:8081"), "/"),
		EngineToken:     os.Getenv("ENGINE_TOKEN"),
		CORSOrigins:     split(env("CORS_ORIGINS", "http://localhost:5173")),
		Production:      env("APP_ENV", "development") == "production",
		ShutdownTimeout: 20 * time.Second,
		JWTPrivateKey:   os.Getenv("JWT_PRIVATE_KEY"),
		AccessTTL:       15 * time.Minute,
		RefreshTTL:      30 * 24 * time.Hour,
		WebhookKey:      os.Getenv("WEBHOOK_KEY"),

		WebhookAllowPrivate: os.Getenv("WEBHOOK_ALLOW_PRIVATE") == "true",
	}
	return c, c.Validate()
}

// Validate rechaza configuraciones inseguras en producción.
func (c Config) Validate() error {
	var problems []string
	u, err := url.Parse(c.EngineURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		problems = append(problems, "ENGINE_URL no es una URL http(s) válida")
	}
	if c.Production {
		if u != nil && u.Scheme != "https" {
			problems = append(problems, "ENGINE_URL debe usar https en producción")
		}
		if c.JWTPrivateKey == "" {
			problems = append(problems, "JWT_PRIVATE_KEY es obligatoria en producción (openssl rand -base64 32)")
		}
		if c.WebhookKey == "" {
			problems = append(problems, "WEBHOOK_KEY es obligatoria en producción (openssl rand -base64 32)")
		}
		if c.WebhookAllowPrivate {
			problems = append(problems, "WEBHOOK_ALLOW_PRIVATE no se permite en producción")
		}
		if len(c.EngineToken) < 32 {
			problems = append(problems, "ENGINE_TOKEN debe tener al menos 32 caracteres en producción")
		}
		if !strings.Contains(c.DatabaseURL, "sslmode=require") && !strings.Contains(c.DatabaseURL, "sslmode=verify") {
			problems = append(problems, "DATABASE_URL debe usar sslmode=require o verify-full en producción")
		}
		for _, o := range c.CORSOrigins {
			if !strings.HasPrefix(o, "https://") {
				problems = append(problems, fmt.Sprintf("CORS_ORIGINS solo admite https:// en producción (%s)", o))
			}
		}
	}
	if len(problems) > 0 {
		return errors.New("configuración inválida:\n  - " + strings.Join(problems, "\n  - "))
	}
	return nil
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func split(s string) []string {
	var out []string
	for p := range strings.SplitSeq(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
