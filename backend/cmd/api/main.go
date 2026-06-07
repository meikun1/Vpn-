// Command api is the Aurora VPN control-plane HTTP server.
//
// Subcommands:
//
//	api            start the HTTP server (default)
//	api migrate up apply pending database migrations
//	api seed       insert demo plans and a demo VPN server
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/meikun1/vpn/internal/api"
	"github.com/meikun1/vpn/internal/auth"
	"github.com/meikun1/vpn/internal/config"
	"github.com/meikun1/vpn/internal/logging"
	"github.com/meikun1/vpn/internal/models"
	"github.com/meikun1/vpn/internal/repo"
	"github.com/meikun1/vpn/internal/service"
	"github.com/meikun1/vpn/internal/store"
	"github.com/meikun1/vpn/internal/wireguard"
	"github.com/meikun1/vpn/migrations"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New(cfg.Env)

	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}

	ctx := context.Background()
	pool, err := store.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	st := repo.New(pool)

	switch cmd {
	case "migrate":
		return runMigrate(ctx, log, pool, args[1:])
	case "seed":
		return runSeed(ctx, log, st)
	case "serve":
		return serve(ctx, cfg, log, st)
	default:
		return fmt.Errorf("unknown command %q (want: serve|migrate|seed)", cmd)
	}
}

func runMigrate(ctx context.Context, log *slog.Logger, pool *pgxpool.Pool, args []string) error {
	direction := "up"
	if len(args) > 0 {
		direction = args[0]
	}
	if direction != "up" {
		return fmt.Errorf("only 'migrate up' is supported")
	}
	applied, err := store.MigrateUp(ctx, pool, migrations.FS)
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		log.Info("migrations up to date")
	} else {
		log.Info("migrations applied", "versions", applied)
	}
	return nil
}

func serve(ctx context.Context, cfg *config.Config, log *slog.Logger, st *repo.Store) error {
	rdb, err := store.NewRedis(ctx, cfg.RedisURL)
	if err != nil {
		log.Warn("redis unavailable, rate limiting disabled", "err", err)
		rdb = nil
	}

	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.TokenIssuer, cfg.AccessTokenTTL)
	authSvc := service.NewAuthService(st, tokens, cfg.TokenIssuer, cfg.RefreshTokenTTL)
	vpnSvc := service.NewVPNService(st)
	billingSvc := service.NewBillingService(st, cfg.StripeWebhookSecret)

	srv := api.NewServer(cfg, log, st, rdb, tokens, authSvc, vpnSvc, billingSvc)

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           srv.Router(),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("api listening", "addr", cfg.HTTPAddr, "env", cfg.Env)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-errCh:
		return err
	case <-stop:
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	}
}

func runSeed(ctx context.Context, log *slog.Logger, st *repo.Store) error {
	plans := []models.Plan{
		{Code: "free", Name: "Free", PriceCents: 0, Currency: "usd", Interval: "none", DeviceLimit: 1, IsActive: true},
		{Code: "monthly", Name: "Monthly", PriceCents: 999, Currency: "usd", Interval: "month", DeviceLimit: 5, IsActive: true},
		{Code: "yearly", Name: "Yearly", PriceCents: 7999, Currency: "usd", Interval: "year", DeviceLimit: 10, IsActive: true},
	}
	for _, p := range plans {
		if err := st.UpsertPlan(ctx, p); err != nil {
			return err
		}
	}
	log.Info("seeded plans", "count", len(plans))

	const demoHost = "fra1.demo.aurora-vpn.example"
	exists, err := st.ServerExistsByHostname(ctx, demoHost)
	if err != nil {
		return err
	}
	if exists {
		log.Info("demo server already present")
		return nil
	}
	kp, err := wireguard.GenerateKeyPair()
	if err != nil {
		return err
	}
	srv := &models.Server{
		Name:       "Frankfurt 1 (demo)",
		Region:     "eu-central",
		Country:    "DE",
		Hostname:   demoHost,
		Endpoint:   demoHost + ":51820",
		PublicKey:  kp.PublicKey,
		SubnetCIDR: "10.7.0.0/24",
		DNS:        "1.1.1.1",
		MaxPeers:   250,
		Status:     models.ServerUp,
	}
	if _, err := st.UpsertServer(ctx, srv); err != nil {
		return err
	}
	log.Info("seeded demo server", "hostname", demoHost, "public_key", kp.PublicKey)
	return nil
}
