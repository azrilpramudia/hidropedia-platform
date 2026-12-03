package content

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/platform/id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const articleColumns = `a.id::text,a.title,a.slug,a.excerpt,a.content,a.status,
 COALESCE(a.category_id::text,''),COALESCE(cat.name,''),COALESCE(cat.slug,''),cat.description,
	 COALESCE(a.cover_media_id::text,''),m.alt_text,
 a.seo_title,a.seo_description,a.published_at,a.created_at,a.updated_at,
 u.id::text,u.name`

func (r *PostgresRepository) ListArticles(ctx context.Context, filters Filters, admin bool) ([]Article, int, error) {
	where, args := articleWhere(filters, admin)
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM articles a `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := "a.published_at DESC NULLS LAST, a.created_at DESC"
	if filters.Sort == "oldest" {
		order = "a.published_at ASC NULLS LAST, a.created_at ASC"
	}
	args = append(args, filters.PageSize, (filters.Page-1)*filters.PageSize)
	columns := strings.Replace(articleColumns, "a.content", "''::text", 1)
	query := `SELECT ` + columns + ` FROM articles a
 LEFT JOIN categories cat ON cat.id=a.category_id LEFT JOIN media m ON m.id=a.cover_media_id
 JOIN users u ON u.id=a.author_id ` + where + fmt.Sprintf(" ORDER BY %s LIMIT $%d OFFSET $%d", order, len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	articles := make([]Article, 0, filters.PageSize)
	for rows.Next() {
		article, err := scanArticle(rows, r.mediaPublicBase)
		if err != nil {
			return nil, 0, err
		}
		articles = append(articles, article)
	}
	return articles, total, rows.Err()
}

func (r *PostgresRepository) GetArticle(ctx context.Context, key string, admin bool) (Article, error) {
	where := "a.slug=$1 AND " + publicPredicate
	if admin {
		where = "a.id::text=$1 AND a.deleted_at IS NULL"
	}
	article, err := scanArticle(r.pool.QueryRow(ctx, `SELECT `+articleColumns+` FROM articles a
 LEFT JOIN categories cat ON cat.id=a.category_id LEFT JOIN media m ON m.id=a.cover_media_id
	 JOIN users u ON u.id=a.author_id WHERE `+where, key), r.mediaPublicBase)
	if err != nil {
		return Article{}, mapNotFound(err)
	}
	article.Tags, err = r.articleTags(ctx, article.ID)
	return article, err
}

func (r *PostgresRepository) SaveArticle(ctx context.Context, authorID string, input ArticleInput, create bool) (Article, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Article{}, err
	}
	defer tx.Rollback(ctx)
	articleID := authorID
	if create {
		articleID, err = id.NewUUID()
		if err != nil {
			return Article{}, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO articles (id,author_id,title,slug,excerpt,content,category_id,cover_media_id,seo_title,seo_description,status,published_at)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'draft',NULL)`, articleID, authorID, input.Title, input.Slug, input.Excerpt, input.Content, input.CategoryID, input.CoverMediaID, input.SEOTitle, input.SEODescription)
	} else {
		_, err = tx.Exec(ctx, `UPDATE articles SET title=$2,slug=$3,excerpt=$4,content=$5,category_id=$6,cover_media_id=$7,
 seo_title=$8,seo_description=$9,updated_at=now() WHERE id=$1 AND deleted_at IS NULL`, authorID, input.Title, input.Slug, input.Excerpt, input.Content, input.CategoryID, input.CoverMediaID, input.SEOTitle, input.SEODescription)
		articleID = authorID
	}
	if err != nil {
		return Article{}, mapConflict(err)
	}
	if !create {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM articles WHERE id=$1 AND deleted_at IS NULL)`, articleID).Scan(&exists); err != nil {
			return Article{}, err
		}
		if !exists {
			return Article{}, ErrNotFound
		}
	}
	if _, err = tx.Exec(ctx, `DELETE FROM article_tags WHERE article_id=$1`, articleID); err != nil {
		return Article{}, err
	}
	for _, tagID := range unique(input.TagIDs) {
		if _, err = tx.Exec(ctx, `INSERT INTO article_tags(article_id,tag_id) VALUES($1,$2)`, articleID, tagID); err != nil {
			return Article{}, mapNotFound(err)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return Article{}, mapConflict(err)
	}
	return r.GetArticle(ctx, articleID, true)
}

func (r *PostgresRepository) SetArticleStatus(ctx context.Context, articleID, status string) error {
	query := `UPDATE articles SET status='draft',published_at=NULL,updated_at=now() WHERE id=$1 AND deleted_at IS NULL`
	if status == "published" {
		query = `UPDATE articles SET status='published',published_at=now(),updated_at=now() WHERE id=$1 AND deleted_at IS NULL`
	}
	tag, err := r.pool.Exec(ctx, query, articleID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) ArchiveArticle(ctx context.Context, articleID string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE articles SET status='archived',published_at=NULL,updated_at=now() WHERE id=$1 AND deleted_at IS NULL`, articleID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) DeleteArticle(ctx context.Context, articleID string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE articles SET status='archived',deleted_at=now(),updated_at=now() WHERE id=$1 AND deleted_at IS NULL`, articleID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

const publicPredicate = `a.status='published' AND a.published_at <= now() AND a.deleted_at IS NULL`

func articleWhere(f Filters, admin bool) (string, []any) {
	parts := []string{"a.deleted_at IS NULL"}
	args := make([]any, 0, 5)
	if !admin {
		parts = append(parts, publicPredicate)
	} else if f.Status != "" {
		args = append(args, f.Status)
		parts = append(parts, fmt.Sprintf("a.status=$%d", len(args)))
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		args = append(args, "%"+q+"%")
		parts = append(parts, fmt.Sprintf("(a.title ILIKE $%d OR COALESCE(a.excerpt,'') ILIKE $%d)", len(args), len(args)))
	}
	if f.Category != "" {
		args = append(args, f.Category)
		parts = append(parts, fmt.Sprintf("EXISTS(SELECT 1 FROM categories c WHERE c.id=a.category_id AND c.slug=$%d)", len(args)))
	}
	if f.Tag != "" {
		args = append(args, f.Tag)
		parts = append(parts, fmt.Sprintf("EXISTS(SELECT 1 FROM article_tags at JOIN tags t ON t.id=at.tag_id WHERE at.article_id=a.id AND t.slug=$%d)", len(args)))
	}
	return "WHERE " + strings.Join(parts, " AND "), args
}

func scanArticle(row interface{ Scan(...any) error }, mediaPublicBase string) (Article, error) {
	var a Article
	var excerpt, categoryID, categoryName, categorySlug, coverID *string
	var seoTitle, seoDescription *string
	var categoryDescription, altText *string
	var publishedAt *time.Time
	var authorID, authorName string
	err := row.Scan(&a.ID, &a.Title, &a.Slug, &excerpt, &a.Content, &a.Status, &categoryID, &categoryName, &categorySlug, &categoryDescription, &coverID, &altText, &seoTitle, &seoDescription, &publishedAt, &a.CreatedAt, &a.UpdatedAt, &authorID, &authorName)
	if err != nil {
		return Article{}, err
	}
	a.Excerpt = excerpt
	a.SEOTitle = seoTitle
	a.SEODescription = seoDescription
	a.PublishedAt = publishedAt
	a.Author = &Author{ID: authorID, Name: authorName}
	a.Tags = []Tag{}
	if categoryID != nil {
		a.Category = &Category{ID: *categoryID, Name: *categoryName, Slug: *categorySlug, Description: categoryDescription}
	}
	if coverID != nil {
		a.CoverImage = &Cover{URL: mediaPublicBase + "/" + *coverID, AltText: altText}
	}
	return a, nil
}

func (r *PostgresRepository) articleTags(ctx context.Context, articleID string) ([]Tag, error) {
	rows, err := r.pool.Query(ctx, `SELECT t.id::text,t.name,t.slug FROM tags t JOIN article_tags at ON at.tag_id=t.id WHERE at.article_id=$1 ORDER BY t.name`, articleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tags := make([]Tag, 0)
	for rows.Next() {
		var t Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func unique(values []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}
func mapNotFound(err error) error {
	if err == pgx.ErrNoRows {
		return ErrNotFound
	}
	if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23503" {
		return ErrNotFound
	}
	return err
}
func mapConflict(err error) error {
	if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
		return ErrConflict
	}
	if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23503" {
		return ErrNotFound
	}
	return err
}
