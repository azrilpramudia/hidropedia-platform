package content

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound   = errors.New("content resource not found")
	ErrConflict   = errors.New("content value already exists")
	ErrInUse      = errors.New("category is assigned to articles")
	ErrValidation = errors.New("content validation failed")
)

type Repository interface {
	ListArticles(context.Context, Filters, bool) ([]Article, int, error)
	GetArticle(context.Context, string, bool) (Article, error)
	SaveArticle(context.Context, string, ArticleInput, bool) (Article, error)
	SetArticleStatus(context.Context, string, string) error
	ArchiveArticle(context.Context, string) error
	DeleteArticle(context.Context, string) error
	ListCategories(context.Context, bool) ([]Category, error)
	GetCategory(context.Context, string, bool, bool) (Category, error)
	SaveCategory(context.Context, string, CategoryInput) (Category, error)
	DeleteCategory(context.Context, string) error
	ListTags(context.Context, bool) ([]Tag, error)
	GetTag(context.Context, string, bool, bool) (Tag, error)
	SaveTag(context.Context, string, TagInput) (Tag, error)
	DeleteTag(context.Context, string) error
}

type PostgresRepository struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}
