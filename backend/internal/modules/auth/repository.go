package auth

import (
	"context"
	"errors"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/platform/id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrAdminAlreadyExists = errors.New("an administrator already exists")

type Repository interface {
	FindUserByEmail(context.Context, string) (User, error)
	CreateSession(context.Context, string, string, []byte, []byte, time.Time) error
	FindSession(context.Context, []byte) (Principal, error)
	RotateSession(context.Context, string, []byte, []byte, []byte, time.Time) error
	RevokeSession(context.Context, string, []byte) error
	CreateInitialAdmin(context.Context, User) error
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) FindUserByEmail(ctx context.Context, email string) (User, error) {
	var user User
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, email, password_hash, is_active FROM users WHERE email = $1`, email,
	).Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.IsActive)
	if err != nil {
		return User{}, err
	}
	if user.IsActive {
		roles, err := r.userRoles(ctx, user.ID)
		if err != nil {
			return User{}, err
		}
		user.Roles = roles
	}
	return user, nil
}

func (r *PostgresRepository) CreateSession(ctx context.Context, sessionID, userID string, tokenHash, csrfHash []byte, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO sessions (id, user_id, token_hash, csrf_token_hash, expires_at)
		 VALUES ($1, $2, $3, $4, $5)`, sessionID, userID, tokenHash, csrfHash, expiresAt,
	)
	return err
}

func (r *PostgresRepository) FindSession(ctx context.Context, tokenHash []byte) (Principal, error) {
	var principal Principal
	err := r.pool.QueryRow(ctx,
		`SELECT s.id, u.id, u.name, u.email, s.csrf_token_hash, s.expires_at
		 FROM sessions s
		 JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = $1 AND s.revoked_at IS NULL AND s.expires_at > now() AND u.is_active = TRUE`, tokenHash,
	).Scan(&principal.SessionID, &principal.ID, &principal.Name, &principal.Email, &principal.CSRFTokenHash, &principal.SessionExpiresAt)
	if err != nil {
		return Principal{}, err
	}
	principal.Roles, err = r.userRoles(ctx, principal.ID)
	return principal, err
}

func (r *PostgresRepository) RotateSession(ctx context.Context, sessionID string, oldHash, newHash, newCSRFHash []byte, expiresAt time.Time) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE sessions SET token_hash = $1, csrf_token_hash = $2, expires_at = $3
		 WHERE id = $4 AND token_hash = $5 AND revoked_at IS NULL AND expires_at > now()`,
		newHash, newCSRFHash, expiresAt, sessionID, oldHash,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *PostgresRepository) RevokeSession(ctx context.Context, sessionID string, tokenHash []byte) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE sessions SET revoked_at = now()
		 WHERE id = $1 AND token_hash = $2 AND revoked_at IS NULL`, sessionID, tokenHash,
	)
	return err
}

func (r *PostgresRepository) CreateInitialAdmin(ctx context.Context, user User) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(741209631)`); err != nil {
		return err
	}
	var adminCount int
	if err := tx.QueryRow(ctx,
		`SELECT count(*) FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE r.name = 'admin'`,
	).Scan(&adminCount); err != nil {
		return err
	}
	if adminCount > 0 {
		return ErrAdminAlreadyExists
	}

	roleID, err := id.NewUUID()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO roles (id, name, description) VALUES ($1, 'admin', 'Administrator with full CMS access.') ON CONFLICT (name) DO NOTHING`, roleID,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO users (id, name, email, password_hash) VALUES ($1, $2, $3, $4)`, user.ID, user.Name, user.Email, user.PasswordHash,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO user_roles (user_id, role_id) SELECT $1, id FROM roles WHERE name = 'admin'`, user.ID,
	); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PostgresRepository) userRoles(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT r.name FROM roles r JOIN user_roles ur ON ur.role_id = r.id WHERE ur.user_id = $1 ORDER BY r.name`, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	roles := make([]string, 0, 1)
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}
