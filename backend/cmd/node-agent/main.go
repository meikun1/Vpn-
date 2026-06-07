// Command node-agent runs on each VPN data-plane node. It programs the local
// WireGuard interface to match the peer set owned by this node and reports
// health/load back to the control plane.
//
// v0.1 is a skeleton: it exposes a health endpoint and runs a reconcile loop
// that currently logs intent. The real implementation will use wgctrl to
// add/remove peers and an mTLS client to the control plane. Keeping the agent
// in this repo ensures the data-plane contract evolves alongside the API.
package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/meikun1/vpn/internal/logging"
)

func main() {
	log := logging.New(getenv("APP_ENV", "development"))

	serverID := getenv("SERVER_ID", "")
	controlPlane := getenv("CONTROL_PLANE_URL", "http://localhost:8080")
	wgInterface := getenv("WG_INTERFACE", "wg0")
	healthAddr := getenv("HEALTH_ADDR", ":9000")
	interval := 15 * time.Second

	log.Info("node-agent starting",
		"server_id", serverID,
		"control_plane", controlPlane,
		"wg_interface", wgInterface,
		"health_addr", healthAddr,
	)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":    "ok",
			"server_id": serverID,
			"interface": wgInterface,
		})
	})
	healthSrv := &http.Server{Addr: healthAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := healthSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("health server failed", "err", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Info("node-agent shutting down")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = healthSrv.Shutdown(shutdownCtx)
			return
		case <-ticker.C:
			reconcile(ctx, log, controlPlane, serverID, wgInterface)
		}
	}
}

// reconcile fetches the authoritative peer set for this node and programs the
// WireGuard interface to match. TODO(v0.2): wgctrl + mTLS to control plane.
func reconcile(_ context.Context, log *slog.Logger, controlPlane, serverID, wgInterface string) {
	log.Debug("reconcile tick (peer sync not yet implemented)",
		"control_plane", controlPlane, "server_id", serverID, "interface", wgInterface)
}

func getenv(k, def string) string {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		return v
	}
	return def
}
