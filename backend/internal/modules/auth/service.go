package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/azrilpramudia/hidropedia-platform/internal/modules/auth/password"
	"github.com/azrilpramudia/hidropedia-platform/internal/platform/id"
	"github.com/jackc/pgx/v5"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidSession     = errors.New("invalid session")
)

type Service struct {
	repository Repository
	sessionTTL time.Duration
	now        func() time.Time
}

func NewService(repository Repository, sessionTTL time.Duration) *Service {
	return &Service{repository: repository, sessionTTL: sessionTTL, now: time.Now}
}

func (s *Service) Login(ctx context.Context, email, rawPassword string) (SessionResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := s.repository.FindUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		password.Verify("", rawPassword)
		return SessionResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return SessionResult{}, err
	}
	if !password.Verify(user.PasswordHash, rawPassword) || !user.IsActive || !hasRole(user.Roles, "admin") {
		return SessionResult{}, ErrInvalidCredentials
	}
	return s.newSession(ctx, user)
}

func hasRole(roles []string, expected string) bool {
	for _, role := range roles {
		if role == expected {
			return true
		}
	}
	return false
}

func (s *Service) AuthenticateSession(ctx context.Context, rawToken string) (Principal, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(rawToken)
	if err != nil || len(decoded) != 32 {
		return Principal{}, ErrInvalidSession
	}
	principal, err := s.repository.FindSession(ctx, tokenHash(rawToken))
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrInvalidSession
	}
	return principal, err
}

func (s *Service) Refresh(ctx context.Context, principal Principal, oldToken string) (SessionResult, error) {
	newToken, err := opaqueToken()
	if err != nil {
		return SessionResult{}, err
	}
	csrfToken, err := opaqueToken()
	if err != nil {
		return SessionResult{}, err
	}
	expiresAt := s.now().Add(s.sessionTTL)
	csrfHash := tokenHash(csrfToken)
	if err := s.repository.RotateSession(ctx, principal.SessionID, tokenHash(oldToken), tokenHash(newToken), csrfHash, expiresAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SessionResult{}, ErrInvalidSession
		}
		return SessionResult{}, err
	}
	principal.CSRFTokenHash = csrfHash
	principal.SessionExpiresAt = expiresAt
	return SessionResult{Principal: principal, Token: newToken, CSRFToken: csrfToken, ExpiresAt: expiresAt}, nil
}

func (s *Service) Logout(ctx context.Context, principal Principal, rawToken string) error {
	if err := s.repository.RevokeSession(ctx, principal.SessionID, tokenHash(rawToken)); err != nil {
		return err
	}
	return nil
}

func (s *Service) CreateInitialAdmin(ctx context.Context, name, email, rawPassword string) error {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	if name == "" || utf8.RuneCountInString(name) > 120 {
		return fmt.Errorf("name must be between 1 and 120 characters")
	}
	if err := password.Validate(rawPassword); err != nil {
		return err
	}
	hash, err := password.Hash(rawPassword)
	if err != nil {
		return err
	}
	userID, err := id.NewUUID()
	if err != nil {
		return err
	}
	return s.repository.CreateInitialAdmin(ctx, User{ID: userID, Name: name, Email: email, PasswordHash: hash, IsActive: true})
}

func (s *Service) newSession(ctx context.Context, user User) (SessionResult, error) {
	sessionID, err := id.NewUUID()
	if err != nil {
		return SessionResult{}, err
	}
	token, err := opaqueToken()
	if err != nil {
		return SessionResult{}, err
	}
	csrfToken, err := opaqueToken()
	if err != nil {
		return SessionResult{}, err
	}
	expiresAt := s.now().Add(s.sessionTTL)
	csrfHash := tokenHash(csrfToken)
	if err := s.repository.CreateSession(ctx, sessionID, user.ID, tokenHash(token), csrfHash, expiresAt); err != nil {
		return SessionResult{}, err
	}
	return SessionResult{
		Principal: Principal{ID: user.ID, Name: user.Name, Email: user.Email, Roles: user.Roles, SessionID: sessionID, CSRFTokenHash: csrfHash, SessionExpiresAt: expiresAt},
		Token:     token,
		CSRFToken: csrfToken,
		ExpiresAt: expiresAt,
	}, nil
}

func opaqueToken() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func tokenHash(value string) []byte {
	hash := sha256.Sum256([]byte(value))
	return hash[:]
}
