package content

import (
	"context"
	"errors"

	"github.com/azrilpramudia/hidropedia-platform/internal/platform/id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *PostgresRepository) ListCategories(ctx context.Context, public bool) ([]Category, error) {
	query := `SELECT id::text,name,slug,description FROM categories ORDER BY name`
	if public {
		query = `SELECT c.id::text,c.name,c.slug,c.description FROM categories c WHERE EXISTS (
 SELECT 1 FROM articles a WHERE a.category_id=c.id AND ` + publicPredicate + `) ORDER BY c.name`
	}
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Category, 0)
	for rows.Next() {
		var item Category
		if err := rows.Scan(&item.ID, &item.Name, &item.Slug, &item.Description); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) GetCategory(ctx context.Context, key string, bySlug, public bool) (Category, error) {
	column := "id::text"
	if bySlug {
		column = "slug"
	}
	var item Category
	query := `SELECT id::text,name,slug,description FROM categories WHERE ` + column + `=$1`
	if public {
		query += ` AND EXISTS(SELECT 1 FROM articles a WHERE a.category_id=categories.id AND ` + publicPredicate + `)`
	}
	err := r.pool.QueryRow(ctx, query, key).Scan(&item.ID, &item.Name, &item.Slug, &item.Description)
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	return item, err
}

func (r *PostgresRepository) SaveCategory(ctx context.Context, key string, input CategoryInput) (Category, error) {
	var err error
	if key == "" {
		key, err = id.NewUUID()
		if err != nil {
			return Category{}, err
		}
		_, err = r.pool.Exec(ctx, `INSERT INTO categories(id,name,slug,description) VALUES($1,$2,$3,$4)`, key, input.Name, input.Slug, input.Description)
	} else {
		var tag pgconn.CommandTag
		tag, err = r.pool.Exec(ctx, `UPDATE categories SET name=$2,slug=$3,description=$4,updated_at=now() WHERE id=$1`, key, input.Name, input.Slug, input.Description)
		if err == nil && tag.RowsAffected() == 0 {
			return Category{}, ErrNotFound
		}
	}
	if err != nil {
		return Category{}, categoryConflict(err)
	}
	return r.GetCategory(ctx, key, false, false)
}

func (r *PostgresRepository) DeleteCategory(ctx context.Context, key string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM categories WHERE id=$1`, key)
	if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23503" {
		return ErrInUse
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) ListTags(ctx context.Context, public bool) ([]Tag, error) {
	query := `SELECT id::text,name,slug FROM tags ORDER BY name`
	if public {
		query = `SELECT t.id::text,t.name,t.slug FROM tags t WHERE EXISTS (
 SELECT 1 FROM article_tags at JOIN articles a ON a.id=at.article_id WHERE at.tag_id=t.id AND ` + publicPredicate + `) ORDER BY t.name`
	}
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Tag, 0)
	for rows.Next() {
		var item Tag
		if err := rows.Scan(&item.ID, &item.Name, &item.Slug); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) GetTag(ctx context.Context, key string, bySlug, public bool) (Tag, error) {
	column := "id::text"
	if bySlug {
		column = "slug"
	}
	var item Tag
	query := `SELECT id::text,name,slug FROM tags WHERE ` + column + `=$1`
	if public {
		query += ` AND EXISTS(SELECT 1 FROM article_tags at JOIN articles a ON a.id=at.article_id WHERE at.tag_id=tags.id AND ` + publicPredicate + `)`
	}
	err := r.pool.QueryRow(ctx, query, key).Scan(&item.ID, &item.Name, &item.Slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return Tag{}, ErrNotFound
	}
	return item, err
}

func (r *PostgresRepository) SaveTag(ctx context.Context, key string, input TagInput) (Tag, error) {
	var err error
	if key == "" {
		key, err = id.NewUUID()
		if err != nil {
			return Tag{}, err
		}
		_, err = r.pool.Exec(ctx, `INSERT INTO tags(id,name,slug) VALUES($1,$2,$3)`, key, input.Name, input.Slug)
	} else {
		var command pgconn.CommandTag
		command, err = r.pool.Exec(ctx, `UPDATE tags SET name=$2,slug=$3 WHERE id=$1`, key, input.Name, input.Slug)
		if err == nil && command.RowsAffected() == 0 {
			return Tag{}, ErrNotFound
		}
	}
	if err != nil {
		return Tag{}, categoryConflict(err)
	}
	return r.GetTag(ctx, key, false, false)
}

func (r *PostgresRepository) DeleteTag(ctx context.Context, key string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM tags WHERE id=$1`, key)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func categoryConflict(err error) error {
	if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
		return ErrConflict
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
