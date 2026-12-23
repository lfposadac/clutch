// Comando api: el servidor HTTP de Clutch.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	api "github.com/lfposadac/clutch/services/api"
	"github.com/lfposadac/clutch/services/api/internal/adapters/crypto"
	"github.com/lfposadac/clutch/services/api/internal/adapters/engine"
	"github.com/lfposadac/clutch/services/api/internal/adapters/httpapi"
	"github.com/lfposadac/clutch/services/api/internal/adapters/postgres"
	"github.com/lfposadac/clutch/services/api/internal/adapters/webhook"
	"github.com/lfposadac/clutch/services/api/internal/app"
	"github.com/lfposadac/clutch/services/api/internal/config"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("arranque fallido", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool); err != nil {
		return err
	}

	jwt, generated, err := crypto.NewJWT(cfg.JWTPrivateKey, cfg.AccessTTL)
	if err != nil {
		return err
	}
	if generated {
		log.Warn("JWT_PRIVATE_KEY vacía: clave temporal; las sesiones no sobreviven un reinicio")
	}
	auth := &app.Auth{Users: postgres.Users{DB: pool}, Refresh: postgres.RefreshTokens{DB: pool},
		Hasher: crypto.DefaultArgon2id(), Tokens: jwt, Now: time.Now, RefreshTTL: cfg.RefreshTTL}

	sealer, randomKey, err := crypto.NewSealer(cfg.WebhookKey)
	if err != nil {
		return err
	}
	if randomKey {
		log.Warn("WEBHOOK_KEY vacía: clave temporal; los webhooks creados dejan de firmar tras un reinicio")
	}
	if cfg.WebhookAllowPrivate {
		log.Warn("WEBHOOK_ALLOW_PRIVATE=true: los webhooks pueden alcanzar la red interna (solo desarrollo)")
	}
	hooks := postgres.Webhooks{DB: pool}
	dispatcher := &webhook.Dispatcher{Queue: hooks, Secret: sealer, Client: webhook.NewClient(cfg.WebhookAllowPrivate, nil),
		Log: log, Now: time.Now}
	go dispatcher.Run(ctx, 5*time.Second)

	eng := engine.New(cfg.EngineURL, cfg.EngineToken)
	organizing := &app.Organizing{Orgs: postgres.Orgs{DB: pool}, Tournaments: postgres.Tournaments{DB: pool}, Now: time.Now}
	srv := &http.Server{
		Addr: cfg.Addr,
		Handler: httpapi.New(httpapi.Deps{Log: log, DB: pool, Spec: api.Spec, CORSOrigins: cfg.CORSOrigins,
			Auth: auth, Tokens: jwt,
			Organizing: organizing, Registering: &app.Registering{Organizing: organizing, Registrations: postgres.Registrations{DB: pool}},
			Playing:  &app.Playing{Organizing: organizing, Brackets: postgres.Brackets{DB: pool}, Engine: eng, NewID: postgres.NewID},
			Webhooks: &app.Webhooks{Organizing: organizing, Store: hooks, Sealer: sealer, NewID: postgres.NewID, AAD: webhook.SecretAAD}}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Info("api escuchando", "addr", cfg.Addr)
		errCh <- srv.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Info("apagando")
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.ShutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
