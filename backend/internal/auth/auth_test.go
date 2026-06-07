package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPasswordHashing(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !CheckPassword(hash, "correct horse battery staple") {
		t.Error("correct password should verify")
	}
	if CheckPassword(hash, "wrong password") {
		t.Error("wrong password must not verify")
	}
}

func TestAccessTokenRoundTrip(t *testing.T) {
	tm := NewTokenManager("this-is-a-sufficiently-long-secret-key!!", "aurora-vpn", time.Minute)
	uid := uuid.New()
	tok, exp, err := tm.IssueAccessToken(uid, "user")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if exp.Before(time.Now()) {
		t.Error("expiry must be in the future")
	}
	claims, err := tm.ParseAccessToken(tok)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.Subject != uid.String() {
		t.Errorf("subject mismatch: %s != %s", claims.Subject, uid)
	}
	if claims.Role != "user" {
		t.Errorf("role mismatch: %s", claims.Role)
	}
}

func TestAccessTokenRejectsWrongSecret(t *testing.T) {
	a := NewTokenManager("this-is-a-sufficiently-long-secret-key!!", "aurora-vpn", time.Minute)
	b := NewTokenManager("a-different-but-also-long-enough-secret!!", "aurora-vpn", time.Minute)
	tok, _, _ := a.IssueAccessToken(uuid.New(), "user")
	if _, err := b.ParseAccessToken(tok); err == nil {
		t.Error("token signed with a different secret must be rejected")
	}
}

func TestRefreshTokenHashing(t *testing.T) {
	tok, hash, err := NewRefreshToken()
	if err != nil {
		t.Fatalf("NewRefreshToken: %v", err)
	}
	if tok == hash {
		t.Error("token and its hash must differ")
	}
	if HashToken(tok) != hash {
		t.Error("HashToken must be deterministic and match")
	}
}

func TestTOTP(t *testing.T) {
	secret, uri, err := GenerateTOTP("aurora-vpn", "user@example.com")
	if err != nil {
		t.Fatalf("GenerateTOTP: %v", err)
	}
	if secret == "" || uri == "" {
		t.Fatal("expected non-empty secret and uri")
	}
	if ValidateTOTP(secret, "000000") && ValidateTOTP(secret, "111111") {
		t.Error("two different fixed codes should not both validate")
	}
}
