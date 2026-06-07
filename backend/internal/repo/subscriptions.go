package repo

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/meikun1/vpn/internal/models"
)

const subCols = `id, user_id, plan_code, status, provider, provider_sub_id,
	current_period_end, created_at, updated_at`

func scanSub(row pgx.Row) (*models.Subscription, error) {
	var s models.Subscription
	err := row.Scan(&s.ID, &s.UserID, &s.PlanCode, &s.Status, &s.Provider,
		&s.ProviderSubID, &s.CurrentPeriodEnd, &s.CreatedAt, &s.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// GetActiveSubscription returns the most recent non-canceled subscription for
// a user, or ErrNotFound.
func (s *Store) GetActiveSubscription(ctx context.Context, userID uuid.UUID) (*models.Subscription, error) {
	return scanSub(s.pool.QueryRow(ctx, `
		SELECT `+subCols+` FROM subscriptions
		WHERE user_id = $1 AND status <> 'canceled'
		ORDER BY created_at DESC
		LIMIT 1`, userID))
}

// UpsertSubscription creates or updates a subscription keyed by provider sub id.
func (s *Store) UpsertSubscription(ctx context.Context, sub *models.Subscription) (*models.Subscription, error) {
	return scanSub(s.pool.QueryRow(ctx, `
		INSERT INTO subscriptions (user_id, plan_code, status, provider, provider_sub_id, current_period_end)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (provider, provider_sub_id) WHERE provider_sub_id IS NOT NULL
		DO UPDATE SET
			plan_code = EXCLUDED.plan_code,
			status = EXCLUDED.status,
			current_period_end = EXCLUDED.current_period_end,
			updated_at = now()
		RETURNING `+subCols,
		sub.UserID, sub.PlanCode, sub.Status, sub.Provider, sub.ProviderSubID, sub.CurrentPeriodEnd))
}

// UpdateSubscriptionStatus sets a new status by provider subscription id.
func (s *Store) UpdateSubscriptionStatus(ctx context.Context, provider, providerSubID, status string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE subscriptions SET status = $3, updated_at = now()
		WHERE provider = $1 AND provider_sub_id = $2`,
		provider, providerSubID, status)
	return err
}
