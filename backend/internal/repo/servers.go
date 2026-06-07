package repo

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/meikun1/vpn/internal/models"
)

const serverCols = `id, name, region, country, hostname, endpoint, public_key,
	subnet_cidr, dns, max_peers, load_pct, status, created_at`

func scanServer(row pgx.Row) (*models.Server, error) {
	var s models.Server
	err := row.Scan(&s.ID, &s.Name, &s.Region, &s.Country, &s.Hostname,
		&s.Endpoint, &s.PublicKey, &s.SubnetCIDR, &s.DNS, &s.MaxPeers,
		&s.LoadPct, &s.Status, &s.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// ListServers returns all servers currently accepting connections (status up),
// ordered by reported load so clients can prefer the least-loaded node.
func (s *Store) ListServers(ctx context.Context) ([]models.Server, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+serverCols+` FROM vpn_servers
		WHERE status = 'up'
		ORDER BY load_pct ASC, region ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Server
	for rows.Next() {
		srv, err := scanServer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *srv)
	}
	return out, rows.Err()
}

func (s *Store) GetServer(ctx context.Context, id uuid.UUID) (*models.Server, error) {
	return scanServer(s.pool.QueryRow(ctx,
		`SELECT `+serverCols+` FROM vpn_servers WHERE id = $1`, id))
}

// UpsertServer registers or updates a node by hostname (used by seed / agent).
func (s *Store) UpsertServer(ctx context.Context, srv *models.Server) (*models.Server, error) {
	return scanServer(s.pool.QueryRow(ctx, `
		INSERT INTO vpn_servers
			(name, region, country, hostname, endpoint, public_key, subnet_cidr, dns, max_peers, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		ON CONFLICT (id) DO NOTHING
		RETURNING `+serverCols,
		srv.Name, srv.Region, srv.Country, srv.Hostname, srv.Endpoint,
		srv.PublicKey, srv.SubnetCIDR, srv.DNS, srv.MaxPeers, statusOrUp(srv.Status)))
}

// ServerExistsByHostname avoids duplicate seeds.
func (s *Store) ServerExistsByHostname(ctx context.Context, hostname string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM vpn_servers WHERE hostname = $1)`, hostname).Scan(&exists)
	return exists, err
}

// UpdateServerLoad records load/health reported by a node-agent.
func (s *Store) UpdateServerLoad(ctx context.Context, id uuid.UUID, loadPct int, status string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE vpn_servers SET load_pct = $2, status = $3 WHERE id = $1`,
		id, loadPct, statusOrUp(status))
	return err
}

func statusOrUp(s string) string {
	if s == "" {
		return models.ServerUp
	}
	return s
}
