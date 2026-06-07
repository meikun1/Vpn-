package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/meikun1/vpn/internal/models"
	"github.com/meikun1/vpn/internal/repo"
	"github.com/meikun1/vpn/internal/wireguard"
)

// VPNService manages servers, devices, and WireGuard config issuance.
type VPNService struct {
	store *repo.Store
}

func NewVPNService(store *repo.Store) *VPNService { return &VPNService{store: store} }

func (s *VPNService) ListServers(ctx context.Context) ([]models.Server, error) {
	return s.store.ListServers(ctx)
}

func (s *VPNService) ListPlans(ctx context.Context) ([]models.Plan, error) {
	return s.store.ListPlans(ctx)
}

func (s *VPNService) ListDevices(ctx context.Context, userID uuid.UUID) ([]models.Device, error) {
	return s.store.ListDevices(ctx, userID)
}

func (s *VPNService) DeleteDevice(ctx context.Context, userID, deviceID uuid.UUID) error {
	return s.store.DeleteDevice(ctx, userID, deviceID)
}

// RegisterDevice validates the client's public key and enforces the plan's
// device limit before persisting the device.
func (s *VPNService) RegisterDevice(ctx context.Context, userID uuid.UUID, name, platform, publicKey string) (*models.Device, error) {
	if !wireguard.ValidPublicKey(publicKey) {
		return nil, ErrInvalidPublicKey
	}
	limit, err := s.deviceLimit(ctx, userID)
	if err != nil {
		return nil, err
	}
	count, err := s.store.CountDevices(ctx, userID)
	if err != nil {
		return nil, err
	}
	if count >= limit {
		return nil, ErrDeviceLimit
	}
	if name == "" {
		name = "device"
	}
	if platform == "" {
		platform = "unknown"
	}
	return s.store.CreateDevice(ctx, &models.Device{
		UserID:    userID,
		Name:      name,
		Platform:  platform,
		PublicKey: publicKey,
	})
}

// IssueConfig allocates (or reuses) a peer on the chosen server and returns a
// ready-to-use wg-quick configuration. Requires an active subscription.
func (s *VPNService) IssueConfig(ctx context.Context, userID, deviceID, serverID uuid.UUID) (string, *models.Peer, error) {
	if err := s.requireEntitlement(ctx, userID); err != nil {
		return "", nil, err
	}
	device, err := s.store.GetUserDevice(ctx, userID, deviceID)
	if err != nil {
		return "", nil, err
	}
	server, err := s.store.GetServer(ctx, serverID)
	if err != nil {
		return "", nil, err
	}
	if server.Status != models.ServerUp {
		return "", nil, ErrServerUnavailable
	}

	peer, err := s.store.AllocatePeer(ctx, device, server)
	if err != nil {
		return "", nil, err
	}

	cfg := wireguard.ClientConfig{
		AddressCIDR:     peer.AllocatedIP + "/32",
		DNS:             server.DNS,
		ServerPublicKey: server.PublicKey,
		Endpoint:        server.Endpoint,
		AllowedIPs:      "0.0.0.0/0, ::/0",
	}
	return cfg.Render(), peer, nil
}

// requireEntitlement returns nil only if the user has an active subscription.
func (s *VPNService) requireEntitlement(ctx context.Context, userID uuid.UUID) error {
	sub, err := s.store.GetActiveSubscription(ctx, userID)
	if errors.Is(err, repo.ErrNotFound) {
		return ErrNotEntitled
	}
	if err != nil {
		return err
	}
	if !sub.IsEntitled(time.Now()) {
		return ErrNotEntitled
	}
	return nil
}

// deviceLimit resolves the user's plan device limit, defaulting to 1 (free).
func (s *VPNService) deviceLimit(ctx context.Context, userID uuid.UUID) (int, error) {
	sub, err := s.store.GetActiveSubscription(ctx, userID)
	if errors.Is(err, repo.ErrNotFound) {
		return 1, nil
	}
	if err != nil {
		return 0, err
	}
	plan, err := s.store.GetPlan(ctx, sub.PlanCode)
	if err != nil {
		return 1, nil //nolint:nilerr // fall back to a safe default
	}
	if plan.DeviceLimit < 1 {
		return 1, nil
	}
	return plan.DeviceLimit, nil
}
