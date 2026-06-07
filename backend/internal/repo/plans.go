package repo

import (
	"context"

	"github.com/meikun1/vpn/internal/models"
)

const planCols = `code, name, price_cents, currency, interval, device_limit, is_active, created_at`

func (s *Store) ListPlans(ctx context.Context) ([]models.Plan, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+planCols+` FROM plans WHERE is_active = TRUE ORDER BY price_cents`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Plan
	for rows.Next() {
		var p models.Plan
		if err := rows.Scan(&p.Code, &p.Name, &p.PriceCents, &p.Currency,
			&p.Interval, &p.DeviceLimit, &p.IsActive, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetPlan(ctx context.Context, code string) (*models.Plan, error) {
	var p models.Plan
	err := s.pool.QueryRow(ctx,
		`SELECT `+planCols+` FROM plans WHERE code = $1`, code).
		Scan(&p.Code, &p.Name, &p.PriceCents, &p.Currency, &p.Interval,
			&p.DeviceLimit, &p.IsActive, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// UpsertPlan inserts or updates a plan (used by seeding).
func (s *Store) UpsertPlan(ctx context.Context, p models.Plan) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO plans (code, name, price_cents, currency, interval, device_limit, is_active)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (code) DO UPDATE SET
			name = EXCLUDED.name,
			price_cents = EXCLUDED.price_cents,
			currency = EXCLUDED.currency,
			interval = EXCLUDED.interval,
			device_limit = EXCLUDED.device_limit,
			is_active = EXCLUDED.is_active`,
		p.Code, p.Name, p.PriceCents, p.Currency, p.Interval, p.DeviceLimit, p.IsActive)
	return err
}
