package contacts

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/platform/id"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresContactInboxLifecycle(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	repository := NewPostgresRepository(pool)
	item, err := repository.Create(ctx, Input{Name: "Contact Integration", Email: "contact-" + uuid(t) + "@example.test", Subject: "Question", Message: "Integration test message"})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(context.Background(), `DELETE FROM contacts WHERE id=$1`, item.ID)
	if err := repository.UpdateStatus(ctx, item.ID, "read"); err != nil {
		t.Fatal(err)
	}
	loaded, err := repository.Get(ctx, item.ID)
	if err != nil || loaded.Status != "read" {
		t.Fatalf("contact=%#v error=%v", loaded, err)
	}
	items, total, err := repository.List(ctx, Filters{Page: 1, PageSize: 20, Status: "read"})
	if err != nil || total < 1 {
		t.Fatalf("contact list total=%d error=%v", total, err)
	}
	found := false
	for _, entry := range items {
		if entry.ID == item.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("updated contact absent from filtered inbox")
	}
	if err := repository.Delete(ctx, item.ID); err != nil {
		t.Fatal(err)
	}
}

func uuid(t *testing.T) string {
	t.Helper()
	value, err := id.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	return value
}
