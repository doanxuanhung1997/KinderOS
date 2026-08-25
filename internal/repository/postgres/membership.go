// Package postgres contains the PostgreSQL implementations of the domain
// repository interfaces. This is the ONLY layer that touches SQL / pgx
// (architecture Rule 4). All business queries are scoped by school_id (ADR-004).
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"kinderos/internal/appctx"
	"kinderos/internal/infrastructure/database"
)

// MembershipRepository implements identity.MembershipRepository over
// school_users.
type MembershipRepository struct {
	pool *pgxpool.Pool
}

// NewMembershipRepository builds the membership repository.
func NewMembershipRepository(pool *pgxpool.Pool) *MembershipRepository {
	return &MembershipRepository{pool: pool}
}

// RolesFor returns the active roles a user holds within a school.
func (r *MembershipRepository) RolesFor(ctx context.Context, userID, schoolID string) ([]appctx.Role, error) {
	const q = `
		SELECT role
		FROM school_users
		WHERE school_id = $1 AND user_id = $2 AND status = 'active'`

	rows, err := database.FromContext(ctx, r.pool).Query(ctx, q, schoolID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []appctx.Role
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, appctx.Role(role))
	}
	return roles, rows.Err()
}
