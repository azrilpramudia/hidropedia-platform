package media

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/azrilpramudia/hidropedia-platform/internal/platform/id"
)

type Service struct {
	repository    Repository
	objects       ObjectStore
	logger        *slog.Logger
	maxUploadSize int64
}

func NewService(repository Repository, objects ObjectStore, maxUploadSize int64, logger *slog.Logger) *Service {
	return &Service{repository: repository, objects: objects, maxUploadSize: maxUploadSize, logger: logger}
}

func (s *Service) Upload(ctx context.Context, uploaderID, filename, claimedType, rawAltText string, data []byte) (Item, error) {
	if int64(len(data)) > s.maxUploadSize {
		return Item{}, ErrTooLarge
	}
	info, originalName, err := ValidateImage(filename, claimedType, data)
	if err != nil {
		return Item{}, err
	}
	altText, err := ValidateAltText(rawAltText)
	if err != nil {
		return Item{}, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	mediaID, err := id.NewUUID()
	if err != nil {
		return Item{}, err
	}
	key := "media/" + mediaID + info.Extension
	if err := s.objects.Put(ctx, key, info.MIMEType, bytes.NewReader(data), int64(len(data))); err != nil {
		return Item{}, fmt.Errorf("store media object: %w", err)
	}
	item, err := s.repository.Create(ctx, uploaderID, originalName, key, info.MIMEType, int64(len(data)), altText, info.Width, info.Height)
	if err != nil {
		if cleanupErr := s.objects.Delete(ctx, key); cleanupErr != nil {
			s.logger.ErrorContext(ctx, "remove uncommitted media object failed", "object_key", key, "error", cleanupErr)
		}
		return Item{}, err
	}
	return item, nil
}

func (s *Service) Open(ctx context.Context, mediaID string) (Item, io.ReadCloser, error) {
	item, err := s.repository.Get(ctx, mediaID)
	if err != nil {
		return Item{}, nil, err
	}
	reader, err := s.objects.Get(ctx, item.ObjectKey)
	if err != nil {
		return Item{}, nil, fmt.Errorf("read media object: %w", err)
	}
	return item, reader, nil
}

func (s *Service) List(ctx context.Context, filters Filters) ([]Item, Page, error) {
	filters = normalizeFilters(filters)
	items, total, err := s.repository.List(ctx, filters)
	return items, pageFor(filters, total), err
}
func (s *Service) Get(ctx context.Context, mediaID string) (Item, error) {
	return s.repository.Get(ctx, mediaID)
}
func (s *Service) Delete(ctx context.Context, mediaID string) error {
	return s.repository.DeleteUnreferenced(ctx, mediaID, func(key string) error { return s.objects.Delete(ctx, key) })
}
