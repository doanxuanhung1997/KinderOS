package identity

import (
	"context"

	"kinderos/internal/appctx"
)

// User is the global login identity (users table, 06-database.md §4.2). It is
// tenant-agnostic; membership/role lives in school_users (ADR-013).
type User struct {
	ID           string
	FullName     string
	Username     string
	Phone        string
	PasswordHash string
	Status       string
}

// Membership is one (school, role) the user holds, with the school name joined
// in for the login response (07-api.md §2.1).
type Membership struct {
	SchoolID   string
	SchoolName string
	Role       appctx.Role
}

// AuthenticatedUser is the identity returned to the client after a successful
// login: who they are plus every (school, role) they may act as.
type AuthenticatedUser struct {
	ID          string
	FullName    string
	Memberships []Membership
}

// UserRepository reads login identities and their memberships. It is the only
// identity read path that touches the users/school_users tables directly for
// authentication (implemented in repository/postgres).
type UserRepository interface {
	// FindByIdentifier looks up an active user by username OR phone (ADR-015:
	// both are unique login identifiers). Returns domain.ErrNotFound if none.
	FindByIdentifier(ctx context.Context, identifier string) (*User, error)
	// FindByID looks up an active user by id. Returns domain.ErrNotFound if none.
	FindByID(ctx context.Context, userID string) (*User, error)
	// MembershipsFor returns the user's active (school, role) memberships.
	MembershipsFor(ctx context.Context, userID string) ([]Membership, error)
}
