package api

import (
	"io"
	"net/http"
)

// handleStripeWebhook verifies the signature and reconciles subscription state.
func (s *Server) handleStripeWebhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "could not read body")
		return
	}
	if err := s.billing.VerifyStripeSignature(payload, r.Header.Get("Stripe-Signature")); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid_signature", "signature verification failed")
		return
	}
	if err := s.billing.HandleStripeWebhook(r.Context(), payload); err != nil {
		writeServiceError(w, s.log, err)
		return
	}
	// Always 200 once accepted so the provider stops retrying.
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
