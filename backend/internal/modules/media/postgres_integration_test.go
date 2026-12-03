package media

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/platform/id"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresMediaDeletionRules(t *testing.T) {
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
	userID, err := id.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users(id,name,email,password_hash) VALUES($1,'Media Test',$2,'test')`, userID, "media-"+userID+"@example.test"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		pool.Exec(context.Background(), `DELETE FROM articles WHERE author_id=$1`, userID)
		pool.Exec(context.Background(), `DELETE FROM media WHERE uploaded_by=$1`, userID)
		pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	}()
	repository := NewPostgresRepository(pool, "http://localhost:5000/api/v1/media")
	item, err := repository.Create(ctx, userID, "garden.png", "media/"+userID+".png", "image/png", 128, nil, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	if item.URL != "http://localhost:5000/api/v1/media/"+item.ID {
		t.Fatalf("media URL=%q", item.URL)
	}
	if err := repository.DeleteUnreferenced(ctx, item.ID, func(key string) error {
		if key != item.ObjectKey {
			t.Fatalf("remove key=%q want=%q", key, item.ObjectKey)
		}
		return nil
	}); err != nil {
		t.Fatalf("delete unreferenced media: %v", err)
	}
	item, err = repository.Create(ctx, userID, "cover.png", "media/cover-"+userID+".png", "image/png", 128, nil, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO articles(id,author_id,title,slug,content,cover_media_id) VALUES($1,$2,'Media cover test',$3,'text',$4)`, mustUUID(t), userID, "media-cover-"+userID, item.ID); err != nil {
		t.Fatal(err)
	}
	if err := repository.DeleteUnreferenced(ctx, item.ID, func(string) error { t.Fatal("referenced media object should not be deleted"); return nil }); err != ErrInUse {
		t.Fatalf("referenced media error=%v want ErrInUse", err)
	}
}

func mustUUID(t *testing.T) string {
	t.Helper()
	value, err := id.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	return value
}
