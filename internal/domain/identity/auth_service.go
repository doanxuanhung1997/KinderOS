package identity

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"kinderos/internal/domain"
)

// AuthService owns the login/refresh flows. It depends only on the
// UserRepository interface and the Issuer (architecture Rule 2/3).
type AuthService struct {
	users  UserRepository
	issuer *Issuer
}

// NewAuthService wires the auth service.
func NewAuthService(users UserRepository, issuer *Issuer) *AuthService {
	return &AuthService{users: users, issuer: issuer}
}

// Login verifies credentials and, on success, returns the authenticated user
// (with memberships) and a fresh token pair. All credential failures collapse
// to ErrUnauthenticated so the response never reveals whether the identifier
// exists or the password was wrong.
func (s *AuthService) Login(ctx context.Context, identifier, password string) (*AuthenticatedUser, *Tokens, error) {
	identifier = strings.TrimSpace(identifier)
	if identifier == "" || password == "" {
		return nil, nil, fmt.Errorf("%w: identifier and password are required", domain.ErrValidation)
	}

	u, err := s.users.FindByIdentifier(ctx, identifier)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, nil, fmt.Errorf("%w: invalid credentials", domain.ErrUnauthenticated)
		}
		return nil, nil, err
	}
	if u.PasswordHash == "" ||
		bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return nil, nil, fmt.Errorf("%w: invalid credentials", domain.ErrUnauthenticated)
	}

	memberships, err := s.users.MembershipsFor(ctx, u.ID)
	if err != nil {
		return nil, nil, err
	}
	tokens, err := s.issuer.Issue(u.ID)
	if err != nil {
		return nil, nil, err
	}
	return &AuthenticatedUser{ID: u.ID, FullName: u.FullName, Memberships: memberships}, tokens, nil
}

// Me returns the authenticated user's profile and memberships. userID comes
// from the verified access token (set by the Auth middleware), so a missing
// user is an integrity issue surfaced as ErrNotFound.
func (s *AuthService) Me(ctx context.Context, userID string) (*AuthenticatedUser, error) {
	u, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	memberships, err := s.users.MembershipsFor(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return &AuthenticatedUser{ID: u.ID, FullName: u.FullName, Memberships: memberships}, nil
}

// Refresh exchanges a valid refresh token for a new token pair. An invalid or
// expired token maps to ErrUnauthenticated.
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*Tokens, error) {
	userID, err := s.issuer.ParseRefresh(strings.TrimSpace(refreshToken))
	if err != nil {
		return nil, fmt.Errorf("%w: invalid refresh token", domain.ErrUnauthenticated)
	}
	return s.issuer.Issue(userID)
}
