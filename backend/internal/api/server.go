// Package api wires HTTP routes to the service layer using chi.
package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/redis/go-redis/v9"

	"github.com/meikun1/vpn/internal/auth"
	"github.com/meikun1/vpn/internal/config"
	"github.com/meikun1/vpn/internal/repo"
	"github.com/meikun1/vpn/internal/service"
)

// Server holds dependencies shared by HTTP handlers.
type Server struct {
	cfg     *config.Config
	log     *slog.Logger
	store   *repo.Store
	redis   *redis.Client
	tokens  *auth.TokenManager
	auth    *service.AuthService
	vpn     *service.VPNService
	billing *service.BillingService
}

func NewServer(
	cfg *config.Config,
	log *slog.Logger,
	store *repo.Store,
	rdb *redis.Client,
	tokens *auth.TokenManager,
	authSvc *service.AuthService,
	vpnSvc *service.VPNService,
	billingSvc *service.BillingService,
) *Server {
	return &Server{
		cfg: cfg, log: log, store: store, redis: rdb, tokens: tokens,
		auth: authSvc, vpn: vpnSvc, billing: billingSvc,
	}
}

// Router builds the HTTP handler tree.
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   s.cfg.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Liveness / readiness.
	r.Get("/healthz", s.handleHealthz)
	r.Get("/readyz", s.handleReadyz)

	r.Route("/v1", func(r chi.Router) {
		// Public auth endpoints (rate-limited).
		r.Group(func(r chi.Router) {
			r.Use(s.rateLimit("auth", s.cfg.LoginRatePerMinute))
			r.Post("/auth/register", s.handleRegister)
			r.Post("/auth/login", s.handleLogin)
			r.Post("/auth/refresh", s.handleRefresh)
			r.Post("/auth/logout", s.handleLogout)
		})

		// Public catalog.
		r.Get("/plans", s.handleListPlans)

		// Billing webhooks (provider-authenticated, not JWT).
		r.Post("/webhooks/stripe", s.handleStripeWebhook)

		// Authenticated endpoints.
		r.Group(func(r chi.Router) {
			r.Use(s.authMiddleware)
			r.Get("/me", s.handleMe)
			r.Delete("/account", s.handleDeleteAccount)

			r.Post("/2fa/setup", s.handle2FASetup)
			r.Post("/2fa/verify", s.handle2FAVerify)

			r.Get("/subscription", s.handleGetSubscription)

			r.Get("/servers", s.handleListServers)

			r.Get("/devices", s.handleListDevices)
			r.Post("/devices", s.handleCreateDevice)
			r.Delete("/devices/{deviceID}", s.handleDeleteDevice)
			r.Post("/devices/{deviceID}/config", s.handleIssueConfig)
		})
	})

	return r
}

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleReadyz(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Pool().Ping(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "db_unavailable", "database not ready")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
