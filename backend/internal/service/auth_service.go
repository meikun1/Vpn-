package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/meikun1/vpn/internal/auth"
	"github.com/meikun1/vpn/internal/models"
	"github.com/meikun1/vpn/internal/repo"
)

// AuthService handles registration, login, token refresh, and 2FA.
type AuthService struct {
	store      *repo.Store
	tokens     *auth.TokenManager
	issuer     string
	refreshTTL time.Duration
}

func NewAuthService(store *repo.Store, tokens *auth.TokenManager, issuer string, refreshTTL time.Duration) *AuthService {
	return &AuthService{store: store, tokens: tokens, issuer: issuer, refreshTTL: refreshTTL}
}

// TokenPair is returned on successful authentication.
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	TokenType    string    `json:"token_type"`
}

// Register creates a new user and returns an initial token pair.
func (s *AuthService) Register(ctx context.Context, email, password string) (*models.User, *TokenPair, error) {
	email = normalizeEmail(email)
	if !validEmail(email) || len(password) < 8 {
		return nil, nil, ErrValidation
	}
	if _, err := s.store.GetUserByEmail(ctx, email); err == nil {
		return nil, nil, ErrEmailTaken
	} else if !errors.Is(err, repo.ErrNotFound) {
		return nil, nil, err
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, nil, err
	}
	user, err := s.store.CreateUser(ctx, email, hash)
	if err != nil {
		return nil, nil, err
	}
	pair, err := s.issueTokens(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	return user, pair, nil
}

// Login verifies credentials and, if 2FA is enabled, the TOTP code.
func (s *AuthService) Login(ctx context.Context, email, password, totpCode string) (*models.User, *TokenPair, error) {
	email = normalizeEmail(email)
	user, err := s.store.GetUserByEmail(ctx, email)
	if errors.Is(err, repo.ErrNotFound) {
		return nil, nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, nil, err
	}
	if user.PasswordHash == "" || !auth.CheckPassword(user.PasswordHash, password) {
		return nil, nil, ErrInvalidCredentials
	}
	if user.TOTPEnabled {
		if strings.TrimSpace(totpCode) == "" {
			return nil, nil, ErrTOTPRequired
		}
		if user.TOTPSecret == nil || !auth.ValidateTOTP(*user.TOTPSecret, totpCode) {
			return nil, nil, ErrTOTPInvalid
		}
	}
	pair, err := s.issueTokens(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	return user, pair, nil
}

// Refresh rotates a refresh token: the old one is revoked and a new pair issued.
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	hash := auth.HashToken(refreshToken)
	stored, err := s.store.GetRefreshToken(ctx, hash)
	if errors.Is(err, repo.ErrNotFound) {
		return nil, ErrInvalidRefresh
	}
	if err != nil {
		return nil, err
	}
	if stored.Revoked || time.Now().After(stored.ExpiresAt) {
		return nil, ErrInvalidRefresh
	}
	user, err := s.store.GetUserByID(ctx, stored.UserID)
	if err != nil {
		return nil, err
	}
	// Rotate: revoke old, issue new.
	if err := s.store.RevokeRefreshToken(ctx, hash); err != nil {
		return nil, err
	}
	return s.issueTokens(ctx, user)
}

// Logout revokes a single refresh token.
func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.store.RevokeRefreshToken(ctx, auth.HashToken(refreshToken))
}

// Begin2FA generates and stores a pending TOTP secret, returning the otpauth URI.
func (s *AuthService) Begin2FA(ctx context.Context, userID uuid.UUID, email string) (secret, uri string, err error) {
	secret, uri, err = auth.GenerateTOTP(s.issuer, email)
	if err != nil {
		return "", "", err
	}
	if err = s.store.SetTOTPSecret(ctx, userID, secret); err != nil {
		return "", "", err
	}
	return secret, uri, nil
}

// Confirm2FA verifies a code against the pending secret and enables 2FA.
func (s *AuthService) Confirm2FA(ctx context.Context, user *models.User, code string) error {
	if user.TOTPSecret == nil {
		return ErrValidation
	}
	if !auth.ValidateTOTP(*user.TOTPSecret, code) {
		return ErrTOTPInvalid
	}
	return s.store.EnableTOTP(ctx, user.ID)
}

func (s *AuthService) issueTokens(ctx context.Context, user *models.User) (*TokenPair, error) {
	access, exp, err := s.tokens.IssueAccessToken(user.ID, string(user.Role))
	if err != nil {
		return nil, err
	}
	refresh, hash, err := auth.NewRefreshToken()
	if err != nil {
		return nil, err
	}
	if err := s.store.StoreRefreshToken(ctx, user.ID, hash, time.Now().Add(s.refreshTTL)); err != nil {
		return nil, err
	}
	return &TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresAt:    exp,
		TokenType:    "Bearer",
	}, nil
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

func validEmail(e string) bool {
	at := strings.IndexByte(e, '@')
	return at > 0 && at < len(e)-1 && strings.IndexByte(e[at+1:], '.') >= 0
}
