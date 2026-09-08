package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kinderos/internal/appctx"
	"kinderos/internal/domain"
	"kinderos/internal/domain/identity"
	"kinderos/internal/infrastructure/database"
)

// UserRepository implements identity.UserRepository over users + school_users.
type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository builds the user repository.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// FindByIdentifier looks up an active user by username OR phone (ADR-015). Both
// are unique login identifiers, so at most one row matches.
func (r *UserRepository) FindByIdentifier(ctx context.Context, identifier string) (*identity.User, error) {
	const q = `
		SELECT id, full_name, coalesce(username,''), coalesce(phone,''),
		       coalesce(password_hash,''), status
		FROM users
		WHERE status = 'active' AND (username = $1 OR phone = $1)
		LIMIT 1`

	var u identity.User
	err := database.FromContext(ctx, r.pool).QueryRow(ctx, q, identifier).Scan(
		&u.ID, &u.FullName, &u.Username, &u.Phone, &u.PasswordHash, &u.Status,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// FindByID looks up an active user by id.
func (r *UserRepository) FindByID(ctx context.Context, userID string) (*identity.User, error) {
	const q = `
		SELECT id, full_name, coalesce(username,''), coalesce(phone,''),
		       coalesce(password_hash,''), status
		FROM users
		WHERE status = 'active' AND id = $1`

	var u identity.User
	err := database.FromContext(ctx, r.pool).QueryRow(ctx, q, userID).Scan(
		&u.ID, &u.FullName, &u.Username, &u.Phone, &u.PasswordHash, &u.Status,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// MembershipsFor returns the user's active (school, role) memberships with the
// school name joined in for the login response.
func (r *UserRepository) MembershipsFor(ctx context.Context, userID string) ([]identity.Membership, error) {
	const q = `
		SELECT su.school_id, s.name, su.role
		FROM school_users su
		JOIN schools s ON s.id = su.school_id
		WHERE su.user_id = $1 AND su.status = 'active'
		ORDER BY s.name, su.role`

	rows, err := database.FromContext(ctx, r.pool).Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var memberships []identity.Membership
	for rows.Next() {
		var m identity.Membership
		var role string
		if err := rows.Scan(&m.SchoolID, &m.SchoolName, &role); err != nil {
			return nil, err
		}
		m.Role = appctx.Role(role)
		memberships = append(memberships, m)
	}
	return memberships, rows.Err()
}
