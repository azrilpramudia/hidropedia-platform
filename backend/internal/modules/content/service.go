package content

import (
	"context"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

type Service struct{ repository Repository }

func NewService(repository Repository) *Service { return &Service{repository: repository} }

func (s *Service) ListArticles(ctx context.Context, filters Filters, admin bool) ([]Article, Page, error) {
	filters = normalizeFilters(filters)
	items, total, err := s.repository.ListArticles(ctx, filters, admin)
	return items, Page{Number: filters.Page, Size: filters.PageSize, Total: total, Pages: int(math.Ceil(float64(total) / float64(filters.PageSize)))}, err
}
func (s *Service) GetArticle(ctx context.Context, key string, admin bool) (Article, error) {
	return s.repository.GetArticle(ctx, key, admin)
}
func (s *Service) SaveArticle(ctx context.Context, key, authorID string, input ArticleInput, create bool) (Article, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Slug = strings.TrimSpace(input.Slug)
	if err := ValidateArticle(input); err != nil {
		return Article{}, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	safeContent, err := sanitizeHTML(input.Content)
	if err != nil {
		return Article{}, err
	}
	input.Content = safeContent
	if create {
		return s.repository.SaveArticle(ctx, authorID, input, true)
	}
	return s.repository.SaveArticle(ctx, key, input, false)
}
func (s *Service) SetArticleStatus(ctx context.Context, id, status string) error {
	return s.repository.SetArticleStatus(ctx, id, status)
}
func (s *Service) ArchiveArticle(ctx context.Context, id string) error {
	return s.repository.ArchiveArticle(ctx, id)
}
func (s *Service) DeleteArticle(ctx context.Context, id string) error {
	return s.repository.DeleteArticle(ctx, id)
}
func (s *Service) ListCategories(ctx context.Context, public bool) ([]Category, error) {
	return s.repository.ListCategories(ctx, public)
}
func (s *Service) GetCategory(ctx context.Context, key string, bySlug, public bool) (Category, error) {
	return s.repository.GetCategory(ctx, key, bySlug, public)
}
func (s *Service) SaveCategory(ctx context.Context, key string, input CategoryInput) (Category, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.TrimSpace(input.Slug)
	if err := ValidateCategory(input); err != nil {
		return Category{}, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	return s.repository.SaveCategory(ctx, key, input)
}
func (s *Service) DeleteCategory(ctx context.Context, key string) error {
	return s.repository.DeleteCategory(ctx, key)
}
func (s *Service) ListTags(ctx context.Context, public bool) ([]Tag, error) {
	return s.repository.ListTags(ctx, public)
}
func (s *Service) GetTag(ctx context.Context, key string, bySlug, public bool) (Tag, error) {
	return s.repository.GetTag(ctx, key, bySlug, public)
}
func (s *Service) SaveTag(ctx context.Context, key string, input TagInput) (Tag, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.TrimSpace(input.Slug)
	if err := ValidateTag(input); err != nil {
		return Tag{}, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	return s.repository.SaveTag(ctx, key, input)
}
func (s *Service) DeleteTag(ctx context.Context, key string) error {
	return s.repository.DeleteTag(ctx, key)
}

func normalizeFilters(f Filters) Filters {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Page > 1_000_000 {
		f.Page = 1_000_000
	}
	if f.PageSize < 1 {
		f.PageSize = 12
	}
	if f.PageSize > 50 {
		f.PageSize = 50
	}
	if f.Sort != "oldest" {
		f.Sort = "newest"
	}
	f.Query = strings.TrimSpace(f.Query)
	if utf8.RuneCountInString(f.Query) > 200 {
		f.Query = string([]rune(f.Query)[:200])
	}
	if f.Status != "" && f.Status != "draft" && f.Status != "published" && f.Status != "archived" {
		f.Status = ""
	}
	return f
}
