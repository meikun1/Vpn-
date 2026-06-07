package repo

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/meikun1/vpn/internal/models"
	"github.com/meikun1/vpn/internal/wireguard"
)

// pgUniqueViolation is the SQLSTATE for a unique-constraint conflict.
const pgUniqueViolation = "23505"

// GetPeer returns the existing peer for a (device, server) pair, or ErrNotFound.
func (s *Store) GetPeer(ctx context.Context, deviceID, serverID uuid.UUID) (*models.Peer, error) {
	var p models.Peer
	err := s.pool.QueryRow(ctx, `
		SELECT id, device_id, server_id, host(allocated_ip), public_key, created_at
		FROM wireguard_peers WHERE device_id = $1 AND server_id = $2`,
		deviceID, serverID).
		Scan(&p.ID, &p.DeviceID, &p.ServerID, &p.AllocatedIP, &p.PublicKey, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// usedIPs returns the set of already-allocated host addresses on a server.
func (s *Store) usedIPs(ctx context.Context, serverID uuid.UUID) (map[string]bool, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT host(allocated_ip) FROM wireguard_peers WHERE server_id = $1`, serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	used := map[string]bool{}
	for rows.Next() {
		var ip string
		if err := rows.Scan(&ip); err != nil {
			return nil, err
		}
		used[ip] = true
	}
	return used, rows.Err()
}

// AllocatePeer returns the existing peer for (device, server) or allocates the
// lowest free tunnel IP in the server's subnet and creates one. It retries on
// concurrent unique-constraint conflicts.
func (s *Store) AllocatePeer(ctx context.Context, device *models.Device, server *models.Server) (*models.Peer, error) {
	if existing, err := s.GetPeer(ctx, device.ID, server.ID); err == nil {
		return existing, nil
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}

	const maxAttempts = 8
	const scanLimit = 4096
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		used, err := s.usedIPs(ctx, server.ID)
		if err != nil {
			return nil, err
		}
		free, err := wireguard.FirstFreeHost(server.SubnetCIDR, used, scanLimit)
		if err != nil {
			return nil, err // subnet exhausted or invalid
		}

		var p models.Peer
		err = s.pool.QueryRow(ctx, `
			INSERT INTO wireguard_peers (device_id, server_id, allocated_ip, public_key)
			VALUES ($1, $2, $3::inet, $4)
			RETURNING id, device_id, server_id, host(allocated_ip), public_key, created_at`,
			device.ID, server.ID, free.String(), device.PublicKey).
			Scan(&p.ID, &p.DeviceID, &p.ServerID, &p.AllocatedIP, &p.PublicKey, &p.CreatedAt)
		if err == nil {
			return &p, nil
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
			// Another request grabbed this IP (or this device, server) — re-check.
			if existing, gerr := s.GetPeer(ctx, device.ID, server.ID); gerr == nil {
				return existing, nil
			}
			lastErr = err
			continue
		}
		return nil, err
	}
	return nil, lastErr
}

// DeletePeer removes a single peer binding.
func (s *Store) DeletePeer(ctx context.Context, deviceID, serverID uuid.UUID) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM wireguard_peers WHERE device_id = $1 AND server_id = $2`,
		deviceID, serverID)
	return err
}

// ListServerPeers returns all peer public keys + IPs for a node (for sync).
func (s *Store) ListServerPeers(ctx context.Context, serverID uuid.UUID) ([]models.Peer, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, device_id, server_id, host(allocated_ip), public_key, created_at
		FROM wireguard_peers WHERE server_id = $1`, serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Peer
	for rows.Next() {
		var p models.Peer
		if err := rows.Scan(&p.ID, &p.DeviceID, &p.ServerID, &p.AllocatedIP,
			&p.PublicKey, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
