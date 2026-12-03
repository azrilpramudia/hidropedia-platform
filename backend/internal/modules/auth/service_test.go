package auth

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/modules/auth/password"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type fakeRepository struct {
	user       User
	userErr    error
	sessionID  string
	tokenHash  []byte
	csrfHash   []byte
	expiresAt  time.Time
	revoked    bool
	adminAdded bool
}

func (f *fakeRepository) FindUserByEmail(context.Context, string) (User, error) {
	return f.user, f.userErr
}

func (f *fakeRepository) CreateSession(_ context.Context, id, _ string, token, csrf []byte, expires time.Time) error {
	f.sessionID, f.tokenHash, f.csrfHash, f.expiresAt = id, token, csrf, expires
	return nil
}

func (f *fakeRepository) FindSession(_ context.Context, token []byte) (Principal, error) {
	if f.revoked || subtle.ConstantTimeCompare(token, f.tokenHash) != 1 {
		return Principal{}, pgx.ErrNoRows
	}
	return Principal{ID: f.user.ID, Name: f.user.Name, Email: f.user.Email, Roles: f.user.Roles, SessionID: f.sessionID, CSRFTokenHash: f.csrfHash, SessionExpiresAt: f.expiresAt}, nil
}

func (f *fakeRepository) RotateSession(_ context.Context, id string, oldHash, newHash, csrfHash []byte, expires time.Time) error {
	if id != f.sessionID || subtle.ConstantTimeCompare(oldHash, f.tokenHash) != 1 || f.revoked {
		return pgx.ErrNoRows
	}
	f.tokenHash, f.csrfHash, f.expiresAt = newHash, csrfHash, expires
	return nil
}

func (f *fakeRepository) RevokeSession(_ context.Context, id string, token []byte) error {
	if id != f.sessionID || subtle.ConstantTimeCompare(token, f.tokenHash) != 1 {
		return nil
	}
	f.revoked = true
	return nil
}

func (f *fakeRepository) CreateInitialAdmin(context.Context, User) error {
	f.adminAdded = true
	return nil
}

func TestLoginSessionRefreshAndLogout(t *testing.T) {
	hash, err := password.Hash("hydroponics secure passphrase")
	if err != nil {
		t.Fatal(err)
	}
	repository := &fakeRepository{user: User{ID: "admin-id", Name: "Admin", Email: "admin@example.com", PasswordHash: hash, IsActive: true, Roles: []string{"admin"}}}
	service := NewService(repository, time.Hour)

	login, err := service.Login(context.Background(), " ADMIN@example.com ", "hydroponics secure passphrase")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if len(login.Token) != 43 || len(repository.tokenHash) != 32 || subtle.ConstantTimeCompare([]byte(login.Token), repository.tokenHash) == 1 {
		t.Fatal("session token was not generated and stored as a hash")
	}
	principal, err := service.AuthenticateSession(context.Background(), login.Token)
	if err != nil || principal.ID != "admin-id" {
		t.Fatalf("AuthenticateSession() principal=%#v error=%v", principal, err)
	}

	refreshed, err := service.Refresh(context.Background(), principal, login.Token)
	if err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}
	if _, err := service.AuthenticateSession(context.Background(), login.Token); !errors.Is(err, ErrInvalidSession) {
		t.Fatalf("old token remains usable after rotation: %v", err)
	}
	if err := service.Logout(context.Background(), refreshed.Principal, refreshed.Token); err != nil {
		t.Fatalf("Logout() error = %v", err)
	}
	if _, err := service.AuthenticateSession(context.Background(), refreshed.Token); !errors.Is(err, ErrInvalidSession) {
		t.Fatalf("session remains usable after logout: %v", err)
	}
}

func TestLoginDoesNotRevealUnknownEmail(t *testing.T) {
	service := NewService(&fakeRepository{userErr: pgx.ErrNoRows}, time.Hour)
	_, err := service.Login(context.Background(), "missing@example.com", "a long enough password")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
}

func TestLoginHandlerSetsHttpOnlySessionAndReadableCSRFToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	hash, err := password.Hash("hydroponics secure passphrase")
	if err != nil {
		t.Fatal(err)
	}
	repository := &fakeRepository{user: User{ID: "admin-id", Name: "Admin", Email: "admin@example.com", PasswordHash: hash, IsActive: true, Roles: []string{"admin"}}}
	handler := NewHTTPHandler(NewService(repository, time.Hour), slog.New(slog.DiscardHandler), false)
	router := gin.New()
	router.POST("/login", handler.Login)
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"ADMIN@example.com","password":"hydroponics secure passphrase"}`))
	request.Header.Set("Content-Type", "application/json")
	result := httptest.NewRecorder()
	router.ServeHTTP(result, request)
	if result.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", result.Code, result.Body.String())
	}
	cookies := result.Result().Cookies()
	if len(cookies) != 2 {
		t.Fatalf("got %d cookies, want session and CSRF cookies", len(cookies))
	}
	var sessionCookie, csrfCookie *http.Cookie
	for _, cookie := range cookies {
		switch cookie.Name {
		case "hidropedia_session":
			sessionCookie = cookie
		case "hidropedia_csrf":
			csrfCookie = cookie
		}
	}
	if sessionCookie == nil || !sessionCookie.HttpOnly || sessionCookie.SameSite != http.SameSiteStrictMode || sessionCookie.Path != "/" {
		t.Fatalf("session cookie attributes are incorrect: %#v", sessionCookie)
	}
	if csrfCookie == nil || csrfCookie.HttpOnly || csrfCookie.Value == "" {
		t.Fatalf("CSRF cookie is missing or inaccessible to the frontend: %#v", csrfCookie)
	}
	if strings.Contains(result.Body.String(), sessionCookie.Value) {
		t.Fatal("login response exposed the session token")
	}
	var payload struct {
		Data struct {
			CSRFToken string `json:"csrf_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(result.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if payload.Data.CSRFToken != csrfCookie.Value {
		t.Fatal("response CSRF token does not match the CSRF cookie")
	}
}
