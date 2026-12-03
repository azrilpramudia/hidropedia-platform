package contacts

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/azrilpramudia/hidropedia-platform/internal/platform/id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound   = errors.New("contact message not found")
	ErrValidation = errors.New("contact validation failed")
)

type PostgresRepository struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, input Input) (Message, error) {
	messageID, err := id.NewUUID()
	if err != nil {
		return Message{}, err
	}
	var item Message
	err = r.pool.QueryRow(ctx, `INSERT INTO contacts(id,name,email,subject,message) VALUES($1,$2,$3,$4,$5)
 RETURNING id::text,name,email,subject,message,status,created_at,updated_at`, messageID, input.Name, input.Email, input.Subject, input.Message).
		Scan(&item.ID, &item.Name, &item.Email, &item.Subject, &item.Message, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func (r *PostgresRepository) List(ctx context.Context, filters Filters) ([]Message, int, error) {
	filters = normalizeFilters(filters)
	query := ""
	args := make([]any, 0, 1)
	if filters.Status != "" {
		args = append(args, filters.Status)
		query = fmt.Sprintf(" WHERE status=$%d", len(args))
	}
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM contacts`+query, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, filters.PageSize, (filters.Page-1)*filters.PageSize)
	rows, err := r.pool.Query(ctx, `SELECT id::text,name,email,subject,message,status,created_at,updated_at FROM contacts`+query+fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]Message, 0, filters.PageSize)
	for rows.Next() {
		var item Message
		if err := rows.Scan(&item.ID, &item.Name, &item.Email, &item.Subject, &item.Message, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *PostgresRepository) Get(ctx context.Context, messageID string) (Message, error) {
	var item Message
	err := r.pool.QueryRow(ctx, `SELECT id::text,name,email,subject,message,status,created_at,updated_at FROM contacts WHERE id=$1`, messageID).
		Scan(&item.ID, &item.Name, &item.Email, &item.Subject, &item.Message, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, ErrNotFound
	}
	return item, err
}

func (r *PostgresRepository) UpdateStatus(ctx context.Context, messageID, status string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE contacts SET status=$2,updated_at=now() WHERE id=$1`, messageID, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, messageID string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM contacts WHERE id=$1`, messageID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func normalizeFilters(filters Filters) Filters {
	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.Page > 1_000_000 {
		filters.Page = 1_000_000
	}
	if filters.PageSize < 1 {
		filters.PageSize = 20
	}
	if filters.PageSize > 100 {
		filters.PageSize = 100
	}
	return filters
}
func page(filters Filters, total int) Page {
	return Page{Number: filters.Page, Size: filters.PageSize, Total: total, Pages: int(math.Ceil(float64(total) / float64(filters.PageSize)))}
}
