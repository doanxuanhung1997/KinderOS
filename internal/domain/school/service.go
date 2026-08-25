package school

import (
	"context"
	"fmt"
	"strings"
	"time"

	"kinderos/internal/domain"
)

// Service holds school business logic. It depends only on the Repository
// interface (architecture Rule 2/3) — it knows nothing about SQL or pgx.
type Service struct {
	repo Repository
}

// NewService wires the school service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// GetByID returns a school within the caller's tenant scope.
func (s *Service) GetByID(ctx context.Context, schoolID string) (*School, error) {
	return s.repo.GetByID(ctx, schoolID)
}

// Update validates and applies a partial update to the school profile.
func (s *Service) Update(ctx context.Context, schoolID string, in UpdateInput) (*School, error) {
	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		return nil, fmt.Errorf("%w: name cannot be empty", domain.ErrValidation)
	}
	if in.Timezone != nil {
		if _, err := time.LoadLocation(*in.Timezone); err != nil {
			return nil, fmt.Errorf("%w: invalid timezone %q", domain.ErrValidation, *in.Timezone)
		}
	}
	return s.repo.Update(ctx, schoolID, in)
}
