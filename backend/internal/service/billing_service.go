package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/meikun1/vpn/internal/models"
	"github.com/meikun1/vpn/internal/repo"
)

// BillingService reconciles subscription state from provider webhooks.
// v0.1 implements the Stripe event shape; Apple/Google adapters slot in the
// same way (normalize → UpsertSubscription / UpdateSubscriptionStatus).
type BillingService struct {
	store         *repo.Store
	webhookSecret string
}

func NewBillingService(store *repo.Store, webhookSecret string) *BillingService {
	return &BillingService{store: store, webhookSecret: webhookSecret}
}

// stripeEvent is the minimal subset of a Stripe event we consume.
type stripeEvent struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data struct {
		Object stripeSubscription `json:"object"`
	} `json:"data"`
}

type stripeSubscription struct {
	ID               string            `json:"id"`
	Status           string            `json:"status"`
	CurrentPeriodEnd int64             `json:"current_period_end"`
	Metadata         map[string]string `json:"metadata"`
}

// VerifyStripeSignature validates the `Stripe-Signature` header against the
// raw body using the configured webhook secret. If no secret is configured
// (dev), verification is skipped.
func (b *BillingService) VerifyStripeSignature(payload []byte, sigHeader string) error {
	if b.webhookSecret == "" {
		return nil // dev mode: accept unsigned
	}
	var timestamp string
	var signatures []string
	for _, part := range strings.Split(sigHeader, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "t":
			timestamp = kv[1]
		case "v1":
			signatures = append(signatures, kv[1])
		}
	}
	if timestamp == "" || len(signatures) == 0 {
		return errors.New("malformed stripe signature header")
	}
	mac := hmac.New(sha256.New, []byte(b.webhookSecret))
	mac.Write([]byte(timestamp + "." + string(payload)))
	expected := hex.EncodeToString(mac.Sum(nil))
	for _, s := range signatures {
		if hmac.Equal([]byte(expected), []byte(s)) {
			return nil
		}
	}
	return errors.New("stripe signature verification failed")
}

// HandleStripeWebhook records the event idempotently and applies subscription
// state changes. It returns nil for already-seen events (no-op).
func (b *BillingService) HandleStripeWebhook(ctx context.Context, payload []byte) error {
	var ev stripeEvent
	if err := json.Unmarshal(payload, &ev); err != nil {
		return fmt.Errorf("%w: invalid json", ErrValidation)
	}
	if ev.ID == "" || ev.Type == "" {
		return fmt.Errorf("%w: missing event id/type", ErrValidation)
	}

	processed, err := b.store.EnsureWebhookEvent(ctx, "stripe", ev.ID, ev.Type)
	if err != nil {
		return err
	}
	if processed {
		return nil // already handled successfully; ignore duplicate delivery
	}

	if err := b.applyStripeEvent(ctx, ev); err != nil {
		return err // leave processed=false so a retry reprocesses
	}
	return b.store.MarkWebhookProcessed(ctx, "stripe", ev.ID)
}

func (b *BillingService) applyStripeEvent(ctx context.Context, ev stripeEvent) error {
	sub := ev.Data.Object
	switch ev.Type {
	case "customer.subscription.created",
		"customer.subscription.updated":
		return b.upsertFromStripe(ctx, sub, mapStripeStatus(sub.Status))
	case "customer.subscription.deleted":
		if sub.ID != "" {
			return b.store.UpdateSubscriptionStatus(ctx, "stripe", sub.ID, models.SubCanceled)
		}
	case "invoice.payment_failed":
		if sub.ID != "" {
			return b.store.UpdateSubscriptionStatus(ctx, "stripe", sub.ID, models.SubPastDue)
		}
	}
	return nil // events we don't act on are still recorded
}

func (b *BillingService) upsertFromStripe(ctx context.Context, sub stripeSubscription, status string) error {
	userIDStr := sub.Metadata["user_id"]
	planCode := sub.Metadata["plan_code"]
	if userIDStr == "" || planCode == "" {
		// Without our metadata we can only update status of an existing sub.
		if sub.ID != "" {
			return b.store.UpdateSubscriptionStatus(ctx, "stripe", sub.ID, status)
		}
		return nil
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return fmt.Errorf("%w: bad user_id metadata", ErrValidation)
	}
	var periodEnd *time.Time
	if sub.CurrentPeriodEnd > 0 {
		t := time.Unix(sub.CurrentPeriodEnd, 0).UTC()
		periodEnd = &t
	}
	subID := sub.ID
	_, err = b.store.UpsertSubscription(ctx, &models.Subscription{
		UserID:           userID,
		PlanCode:         planCode,
		Status:           status,
		Provider:         "stripe",
		ProviderSubID:    &subID,
		CurrentPeriodEnd: periodEnd,
	})
	return err
}

// mapStripeStatus normalizes Stripe statuses to our vocabulary.
func mapStripeStatus(s string) string {
	switch s {
	case "active":
		return models.SubActive
	case "trialing":
		return models.SubTrialing
	case "past_due", "unpaid":
		return models.SubPastDue
	case "canceled", "incomplete_expired":
		return models.SubCanceled
	default:
		return models.SubIncomplete
	}
}
