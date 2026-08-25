package school

import "context"

// Repository is the persistence contract for schools. The implementation lives
// in repository/postgres and is the only place that knows SQL (architecture
// Rule 3/4).
type Repository interface {
	// GetByID returns the school, or domain.ErrNotFound.
	GetByID(ctx context.Context, schoolID string) (*School, error)
	// Update applies a partial update and returns the updated school.
	Update(ctx context.Context, schoolID string, in UpdateInput) (*School, error)
}
