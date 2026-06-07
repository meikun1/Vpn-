package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/meikun1/vpn/internal/repo"
	"github.com/meikun1/vpn/internal/service"
)

// errorBody is the uniform error envelope returned by the API.
type errorBody struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, errorBody{Error: code, Message: msg})
}

// writeServiceError maps domain errors to appropriate HTTP statuses.
func writeServiceError(w http.ResponseWriter, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, service.ErrValidation):
		writeError(w, http.StatusBadRequest, "validation_error", "invalid request")
	case errors.Is(err, service.ErrEmailTaken):
		writeError(w, http.StatusConflict, "email_taken", "email already registered")
	case errors.Is(err, service.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "invalid email or password")
	case errors.Is(err, service.ErrTOTPRequired):
		writeError(w, http.StatusUnauthorized, "totp_required", "two-factor code required")
	case errors.Is(err, service.ErrTOTPInvalid):
		writeError(w, http.StatusUnauthorized, "totp_invalid", "invalid two-factor code")
	case errors.Is(err, service.ErrInvalidRefresh):
		writeError(w, http.StatusUnauthorized, "invalid_refresh", "invalid or expired refresh token")
	case errors.Is(err, service.ErrNotEntitled):
		writeError(w, http.StatusPaymentRequired, "not_entitled", "an active subscription is required")
	case errors.Is(err, service.ErrDeviceLimit):
		writeError(w, http.StatusForbidden, "device_limit", "device limit reached for your plan")
	case errors.Is(err, service.ErrInvalidPublicKey):
		writeError(w, http.StatusBadRequest, "invalid_public_key", "invalid WireGuard public key")
	case errors.Is(err, service.ErrServerUnavailable):
		writeError(w, http.StatusServiceUnavailable, "server_unavailable", "selected server is unavailable")
	case errors.Is(err, repo.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
	default:
		log.Error("unhandled error", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "something went wrong")
	}
}

// decodeJSON reads and validates a JSON request body.
func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
