// Package service holds business logic that composes repositories and auth
// primitives. Handlers stay thin; rules (entitlement, device limits, 2FA)
// live here.
package service

import "errors"

var (
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrTOTPRequired       = errors.New("two-factor code required")
	ErrTOTPInvalid        = errors.New("invalid two-factor code")
	ErrInvalidRefresh     = errors.New("invalid or expired refresh token")
	ErrNotEntitled        = errors.New("no active subscription")
	ErrDeviceLimit        = errors.New("device limit reached for your plan")
	ErrInvalidPublicKey   = errors.New("invalid WireGuard public key")
	ErrServerUnavailable  = errors.New("selected server is unavailable")
	ErrValidation         = errors.New("validation failed")
)
