package storage

import (
	"bytes"
	"context"
	"io"
	"os"
	"testing"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/platform/id"
)

func TestS3ObjectLifecycle(t *testing.T) {
	endpoint := os.Getenv("S3_TEST_ENDPOINT")
	if endpoint == "" {
		t.Skip("S3_TEST_ENDPOINT is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	store, err := NewS3(ctx, endpoint, envOr("S3_TEST_REGION", "garage"), envOr("S3_TEST_BUCKET", "hidropedia-media"), os.Getenv("S3_TEST_ACCESS_KEY"), os.Getenv("S3_TEST_SECRET_KEY"))
	if err != nil {
		t.Fatalf("create S3 client: %v", err)
	}
	key, err := id.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	key = "integration-tests/" + key + ".txt"
	payload := []byte("S3 object lifecycle")
	if err := store.Put(ctx, key, "text/plain", bytes.NewReader(payload), int64(len(payload))); err != nil {
		t.Fatalf("put object: %v", err)
	}
	reader, err := store.Get(ctx, key)
	if err != nil {
		t.Fatalf("get object: %v", err)
	}
	defer reader.Close()
	received, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(received, payload) {
		t.Fatalf("object content=%q want=%q", received, payload)
	}
	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("delete object: %v", err)
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
