package content

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/platform/id"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresContentLifecycle(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	repo := NewPostgresRepository(pool)
	suffix, err := id.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	userID, categoryID, tagID := suffix, "", ""
	categoryID, err = id.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	tagID, err = id.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `INSERT INTO users(id,name,email,password_hash) VALUES($1,'Content Test',$2,'test')`, userID, "content-"+suffix+"@example.test"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		pool.Exec(context.Background(), `DELETE FROM articles WHERE author_id=$1`, userID)
		pool.Exec(context.Background(), `DELETE FROM categories WHERE id=$1`, categoryID)
		pool.Exec(context.Background(), `DELETE FROM tags WHERE id=$1`, tagID)
		pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	}()
	if _, err = repo.SaveCategory(ctx, "", CategoryInput{Name: "Test Category " + suffix[:8], Slug: "test-category-" + suffix[:8]}); err != nil {
		t.Fatal(err)
	}
	category, err := repo.GetCategory(ctx, "test-category-"+suffix[:8], true, false)
	if err != nil {
		t.Fatal(err)
	}
	categoryID = category.ID
	if _, err = pool.Exec(ctx, `INSERT INTO tags(id,name,slug) VALUES($1,$2,$3)`, tagID, "Test Tag "+suffix[:8], "test-tag-"+suffix[:8]); err != nil {
		t.Fatal(err)
	}
	input := ArticleInput{Title: "Test Article " + suffix[:8], Slug: "test-article-" + suffix[:8], Content: "<p>Safe content</p>", CategoryID: &categoryID, TagIDs: []string{tagID}}
	article, err := repo.SaveArticle(ctx, userID, input, true)
	if err != nil {
		t.Fatalf("create article: %v", err)
	}
	public, _, err := repo.ListArticles(ctx, Filters{Page: 1, PageSize: 12}, false)
	if err != nil {
		t.Fatal(err)
	}
	if containsArticle(public, article.ID) {
		t.Fatal("draft appeared in public article listing")
	}
	if err := repo.SetArticleStatus(ctx, article.ID, "published"); err != nil {
		t.Fatal(err)
	}
	public, _, err = repo.ListArticles(ctx, Filters{Page: 1, PageSize: 12, Category: category.Slug, Tag: "test-tag-" + suffix[:8]}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !containsArticle(public, article.ID) {
		t.Fatal("published article absent from filtered public listing")
	}
	detail, err := repo.GetArticle(ctx, article.Slug, false)
	if err != nil || len(detail.Tags) != 1 || detail.Category == nil {
		t.Fatalf("public article details=%#v err=%v", detail, err)
	}
	if _, err := repo.GetArticle(ctx, fmt.Sprintf("%s", article.ID), false); err == nil {
		t.Fatal("public endpoint accepted article ID as slug")
	}
	adminList, _, err := repo.ListArticles(ctx, Filters{Page: 1, PageSize: 12, Status: "published"}, true)
	if err != nil || !containsArticle(adminList, article.ID) {
		t.Fatalf("admin article list=%#v error=%v", adminList, err)
	}
	for _, item := range adminList {
		if item.ID == article.ID && item.Content != "" {
			t.Fatal("admin list returned article body in summary response")
		}
	}
	if _, err := repo.SaveCategory(ctx, category.ID, CategoryInput{Name: "Updated Category " + suffix[:8], Slug: "updated-category-" + suffix[:8]}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SaveTag(ctx, tagID, TagInput{Name: "Updated Tag " + suffix[:8], Slug: "updated-tag-" + suffix[:8]}); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteCategory(ctx, category.ID); err != ErrInUse {
		t.Fatalf("delete used category error=%v, want ErrInUse", err)
	}
	if err := repo.SetArticleStatus(ctx, article.ID, "draft"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.GetArticle(ctx, article.Slug, false); err != ErrNotFound {
		t.Fatalf("draft detail error=%v, want ErrNotFound", err)
	}
	if err := repo.ArchiveArticle(ctx, article.ID); err != nil {
		t.Fatal(err)
	}
	adminList, _, err = repo.ListArticles(ctx, Filters{Page: 1, PageSize: 12, Status: "archived"}, true)
	if err != nil || !containsArticle(adminList, article.ID) {
		t.Fatalf("archived article list=%#v error=%v", adminList, err)
	}
}

func containsArticle(items []Article, id string) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}
