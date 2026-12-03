package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/modules/auth/password"
	"github.com/azrilpramudia/hidropedia-platform/internal/platform/id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresAuthSessionLifecycle(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	defer pool.Close()
	repository := NewPostgresRepository(pool)

	userID, err := id.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	passwordHash, err := password.Hash("test administrator password")
	if err != nil {
		t.Fatal(err)
	}
	user := User{ID: userID, Name: "Integration Admin", Email: "integration-" + userID + "@example.test", PasswordHash: passwordHash}
	if err := repository.CreateInitialAdmin(ctx, user); err != nil {
		t.Fatalf("create initial admin: %v", err)
	}
	defer pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, userID)

	loadedUser, err := repository.FindUserByEmail(ctx, user.Email)
	if err != nil || !loadedUser.IsActive || len(loadedUser.Roles) != 1 || loadedUser.Roles[0] != "admin" {
		t.Fatalf("load admin user=%#v error=%v", loadedUser, err)
	}
	if err := repository.CreateInitialAdmin(ctx, User{}); !errors.Is(err, ErrAdminAlreadyExists) {
		t.Fatalf("second bootstrap error=%v, want ErrAdminAlreadyExists", err)
	}

	sessionID, err := id.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	oldTokenHash := sha256.Sum256([]byte("old session token"))
	newTokenHash := sha256.Sum256([]byte("new session token"))
	csrfHash := sha256.Sum256([]byte("csrf token"))
	expiresAt := time.Now().Add(time.Hour)
	if err := repository.CreateSession(ctx, sessionID, userID, oldTokenHash[:], csrfHash[:], expiresAt); err != nil {
		t.Fatalf("create session: %v", err)
	}
	principal, err := repository.FindSession(ctx, oldTokenHash[:])
	if err != nil || principal.ID != userID || principal.SessionID != sessionID {
		t.Fatalf("find session principal=%#v error=%v", principal, err)
	}

	newCSRFHash := sha256.Sum256([]byte("rotated csrf token"))
	if err := repository.RotateSession(ctx, sessionID, oldTokenHash[:], newTokenHash[:], newCSRFHash[:], expiresAt.Add(time.Hour)); err != nil {
		t.Fatalf("rotate session: %v", err)
	}
	if _, err := repository.FindSession(ctx, oldTokenHash[:]); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("old session token lookup error=%v, want no rows", err)
	}
	if err := repository.RevokeSession(ctx, sessionID, newTokenHash[:]); err != nil {
		t.Fatalf("revoke session: %v", err)
	}
	if _, err := repository.FindSession(ctx, newTokenHash[:]); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("revoked session lookup error=%v, want no rows", err)
	}
}
