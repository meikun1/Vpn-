package repo

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/meikun1/vpn/internal/models"
)

const deviceCols = `id, user_id, name, platform, public_key, created_at, last_seen_at`

func scanDevice(row pgx.Row) (*models.Device, error) {
	var d models.Device
	err := row.Scan(&d.ID, &d.UserID, &d.Name, &d.Platform, &d.PublicKey,
		&d.CreatedAt, &d.LastSeenAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *Store) CreateDevice(ctx context.Context, d *models.Device) (*models.Device, error) {
	return scanDevice(s.pool.QueryRow(ctx, `
		INSERT INTO devices (user_id, name, platform, public_key)
		VALUES ($1,$2,$3,$4)
		RETURNING `+deviceCols,
		d.UserID, d.Name, d.Platform, d.PublicKey))
}

func (s *Store) ListDevices(ctx context.Context, userID uuid.UUID) ([]models.Device, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+deviceCols+` FROM devices WHERE user_id = $1 ORDER BY created_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Device
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, rows.Err()
}

func (s *Store) CountDevices(ctx context.Context, userID uuid.UUID) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM devices WHERE user_id = $1`, userID).Scan(&n)
	return n, err
}

// GetUserDevice fetches a device ensuring it belongs to the user.
func (s *Store) GetUserDevice(ctx context.Context, userID, deviceID uuid.UUID) (*models.Device, error) {
	return scanDevice(s.pool.QueryRow(ctx,
		`SELECT `+deviceCols+` FROM devices WHERE id = $1 AND user_id = $2`,
		deviceID, userID))
}

// DeleteDevice removes a device (and cascades its peers) for a user.
func (s *Store) DeleteDevice(ctx context.Context, userID, deviceID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM devices WHERE id = $1 AND user_id = $2`, deviceID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
