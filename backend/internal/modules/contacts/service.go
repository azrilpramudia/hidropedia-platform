package contacts

import (
	"context"
	"fmt"
	"strings"
)

type Service struct{ repository Repository }

func NewService(repository Repository) *Service { return &Service{repository: repository} }

func (s *Service) Submit(ctx context.Context, input Input) (Message, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.Subject = strings.TrimSpace(input.Subject)
	input.Message = strings.TrimSpace(input.Message)
	if err := Validate(input); err != nil {
		return Message{}, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	return s.repository.Create(ctx, input)
}

func (s *Service) List(ctx context.Context, filters Filters) ([]Message, Page, error) {
	filters = normalize(filters)
	items, total, err := s.repository.List(ctx, filters)
	return items, page(filters, total), err
}
func (s *Service) Get(ctx context.Context, id string) (Message, error) {
	return s.repository.Get(ctx, id)
}
func (s *Service) UpdateStatus(ctx context.Context, id, status string) error {
	if status != "new" && status != "read" && status != "archived" {
		return fmt.Errorf("%w: status must be new, read, or archived", ErrValidation)
	}
	return s.repository.UpdateStatus(ctx, id, status)
}
func (s *Service) Delete(ctx context.Context, id string) error { return s.repository.Delete(ctx, id) }

func normalize(f Filters) Filters {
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
	if f.Status != "" && f.Status != "new" && f.Status != "read" && f.Status != "archived" {
		f.Status = ""
	}
	return f
}
