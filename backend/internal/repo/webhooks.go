package repo

import "context"

// EnsureWebhookEvent records the event if not already present and returns
// whether it has already been *processed*. The event is inserted with
// processed=false; processing is confirmed separately via MarkWebhookProcessed.
//
// This ordering matters for idempotency: an event that was recorded but whose
// processing failed remains processed=false, so a provider retry reprocesses it
// rather than being silently skipped.
func (s *Store) EnsureWebhookEvent(ctx context.Context, provider, eventID, eventType string) (processed bool, err error) {
	if _, err = s.pool.Exec(ctx, `
		INSERT INTO webhook_events (provider, event_id, type)
		VALUES ($1, $2, $3)
		ON CONFLICT (provider, event_id) DO NOTHING`,
		provider, eventID, eventType); err != nil {
		return false, err
	}
	err = s.pool.QueryRow(ctx,
		`SELECT processed FROM webhook_events WHERE provider = $1 AND event_id = $2`,
		provider, eventID).Scan(&processed)
	return processed, err
}

// MarkWebhookProcessed flags an event as successfully handled.
func (s *Store) MarkWebhookProcessed(ctx context.Context, provider, eventID string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE webhook_events SET processed = TRUE WHERE provider = $1 AND event_id = $2`,
		provider, eventID)
	return err
}
