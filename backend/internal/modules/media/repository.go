package media

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound          = errors.New("media not found")
	ErrInUse             = errors.New("media is referenced by an article")
	ErrTooLarge          = errors.New("media exceeds the size limit")
	ErrUnsupportedType   = errors.New("unsupported or invalid image type")
	ErrInvalidDimensions = errors.New("image dimensions exceed the permitted limits")
	ErrValidation        = errors.New("media validation failed")
)

type ObjectStore interface {
	Put(context.Context, string, string, io.Reader, int64) error
	Get(context.Context, string) (io.ReadCloser, error)
	Delete(context.Context, string) error
}

type PostgresRepository struct {
	pool       *pgxpool.Pool
	publicBase string
}

func NewPostgresRepository(pool *pgxpool.Pool, publicBase string) *PostgresRepository {
	return &PostgresRepository{pool: pool, publicBase: strings.TrimRight(publicBase, "/")}
}

func (r *PostgresRepository) Create(ctx context.Context, uploaderID, originalName, key, mimeType string, size int64, altText *string, width, height int) (Item, error) {
	var item Item
	err := r.pool.QueryRow(ctx, `INSERT INTO media(id,uploaded_by,original_name,object_key,mime_type,size_bytes,alt_text,width,height)
 VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,$6,$7,$8)
 RETURNING id::text,original_name,object_key,mime_type,size_bytes,alt_text,width,height,created_at`, uploaderID, originalName, key, mimeType, size, altText, width, height).
		Scan(&item.ID, &item.OriginalName, &item.ObjectKey, &item.MIMEType, &item.SizeBytes, &item.AltText, &item.Width, &item.Height, &item.CreatedAt)
	if err != nil {
		return Item{}, fmt.Errorf("insert media metadata: %w", err)
	}
	item.URL = r.publicBase + "/" + item.ID
	return item, nil
}

func (r *PostgresRepository) Get(ctx context.Context, id string) (Item, error) {
	var item Item
	err := r.pool.QueryRow(ctx, `SELECT id::text,original_name,object_key,mime_type,size_bytes,alt_text,width,height,created_at FROM media WHERE id=$1`, id).
		Scan(&item.ID, &item.OriginalName, &item.ObjectKey, &item.MIMEType, &item.SizeBytes, &item.AltText, &item.Width, &item.Height, &item.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, ErrNotFound
	}
	if err != nil {
		return Item{}, err
	}
	item.URL = r.publicBase + "/" + item.ID
	return item, nil
}

func (r *PostgresRepository) List(ctx context.Context, filters Filters) ([]Item, int, error) {
	filters = normalizeFilters(filters)
	query := " WHERE TRUE"
	args := make([]any, 0, 1)
	if filters.Query != "" {
		args = append(args, "%"+filters.Query+"%")
		query = fmt.Sprintf(" WHERE (original_name ILIKE $%d OR COALESCE(alt_text,'') ILIKE $%d)", len(args), len(args))
	}
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM media`+query, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, filters.PageSize, (filters.Page-1)*filters.PageSize)
	rows, err := r.pool.Query(ctx, `SELECT id::text,original_name,object_key,mime_type,size_bytes,alt_text,width,height,created_at FROM media`+query+fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]Item, 0, filters.PageSize)
	for rows.Next() {
		var item Item
		if err := rows.Scan(&item.ID, &item.OriginalName, &item.ObjectKey, &item.MIMEType, &item.SizeBytes, &item.AltText, &item.Width, &item.Height, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		item.URL = r.publicBase + "/" + item.ID
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *PostgresRepository) DeleteUnreferenced(ctx context.Context, id string, removeObject func(string) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var key string
	if err := tx.QueryRow(ctx, `SELECT object_key FROM media WHERE id=$1 FOR UPDATE`, id).Scan(&key); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	var referenced bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM articles WHERE cover_media_id=$1)`, id).Scan(&referenced); err != nil {
		return err
	}
	if referenced {
		return ErrInUse
	}
	if err := removeObject(key); err != nil {
		return fmt.Errorf("remove stored media object: %w", err)
	}
	tag, err := tx.Exec(ctx, `DELETE FROM media WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}

func normalizeFilters(f Filters) Filters {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Page > 1_000_000 {
		f.Page = 1_000_000
	}
	if f.PageSize < 1 {
		f.PageSize = 20
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}
	f.Query = strings.TrimSpace(f.Query)
	if utf8.RuneCountInString(f.Query) > 200 {
		f.Query = string([]rune(f.Query)[:200])
	}
	return f
}
func pageFor(f Filters, total int) Page {
	return Page{Number: f.Page, Size: f.PageSize, Total: total, Pages: int(math.Ceil(float64(total) / float64(f.PageSize)))}
}
