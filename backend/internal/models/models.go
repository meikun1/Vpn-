// Package models holds the domain types shared across repositories and services.
package models

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

// Subscription statuses (aligned with common billing-provider vocabularies).
const (
	SubActive     = "active"
	SubTrialing   = "trialing"
	SubPastDue    = "past_due"
	SubCanceled   = "canceled"
	SubIncomplete = "incomplete"
)

// Server statuses.
const (
	ServerUp       = "up"
	ServerDraining = "draining"
	ServerDown     = "down"
)

type Plan struct {
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	PriceCents  int       `json:"price_cents"`
	Currency    string    `json:"currency"`
	Interval    string    `json:"interval"`
	DeviceLimit int       `json:"device_limit"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

type User struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email"`
	PasswordHash  string    `json:"-"`
	OAuthProvider *string   `json:"-"`
	OAuthSubject  *string   `json:"-"`
	TOTPSecret    *string   `json:"-"`
	TOTPEnabled   bool      `json:"totp_enabled"`
	Role          Role      `json:"role"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Subscription struct {
	ID               uuid.UUID  `json:"id"`
	UserID           uuid.UUID  `json:"user_id"`
	PlanCode         string     `json:"plan_code"`
	Status           string     `json:"status"`
	Provider         string     `json:"provider"`
	ProviderSubID    *string    `json:"provider_sub_id,omitempty"`
	CurrentPeriodEnd *time.Time `json:"current_period_end,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// IsEntitled reports whether the subscription currently grants VPN access.
func (s *Subscription) IsEntitled(now time.Time) bool {
	if s == nil {
		return false
	}
	switch s.Status {
	case SubActive, SubTrialing:
		if s.CurrentPeriodEnd == nil {
			return true
		}
		return now.Before(*s.CurrentPeriodEnd)
	default:
		return false
	}
}

type Server struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	Region     string    `json:"region"`
	Country    string    `json:"country"`
	Hostname   string    `json:"hostname"`
	Endpoint   string    `json:"endpoint"`
	PublicKey  string    `json:"public_key"`
	SubnetCIDR string    `json:"subnet_cidr"`
	DNS        string    `json:"dns"`
	MaxPeers   int       `json:"max_peers"`
	LoadPct    int       `json:"load_pct"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type Device struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	Name       string     `json:"name"`
	Platform   string     `json:"platform"`
	PublicKey  string     `json:"public_key"`
	CreatedAt  time.Time  `json:"created_at"`
	LastSeenAt *time.Time `json:"last_seen_at,omitempty"`
}

type Peer struct {
	ID          uuid.UUID `json:"id"`
	DeviceID    uuid.UUID `json:"device_id"`
	ServerID    uuid.UUID `json:"server_id"`
	AllocatedIP string    `json:"allocated_ip"`
	PublicKey   string    `json:"public_key"`
	CreatedAt   time.Time `json:"created_at"`
}
