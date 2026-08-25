package identity

import (
	"context"

	"kinderos/internal/appctx"
)

// MembershipRepository reads a user's roles within a school from school_users
// (ADR-013 source of truth). Implemented in repository/postgres.
type MembershipRepository interface {
	// RolesFor returns the active roles the user holds in the school.
	RolesFor(ctx context.Context, userID, schoolID string) ([]appctx.Role, error)
}

// MembershipService resolves membership for the tenant middleware. It satisfies
// middleware.MembershipResolver.
type MembershipService struct {
	repo MembershipRepository
}

// NewMembershipService wires the membership resolver.
func NewMembershipService(repo MembershipRepository) *MembershipService {
	return &MembershipService{repo: repo}
}

// Roles returns the roles the user holds in the school.
func (s *MembershipService) Roles(ctx context.Context, userID, schoolID string) ([]appctx.Role, error) {
	return s.repo.RolesFor(ctx, userID, schoolID)
}
