// Package appctx carries request-scoped identity and tenant information through
// the call chain (Controller -> Service -> Repository) via context.Context.
//
// Per ADR-011, every business request resolves an acting context of
// (school_id, user_id, acting_role). The tenant is NEVER trusted from the
// client body; it is resolved by middleware from the authenticated identity
// and the X-School-Id header, then verified against school_users membership.
package appctx

import "context"

// Role is the acting role for the current request (ADR-011).
type Role string

const (
	RoleOwner   Role = "owner"
	RoleAdmin   Role = "admin"
	RoleTeacher Role = "teacher"
	RoleParent  Role = "parent"
)

type ctxKey int

const (
	keyUserID ctxKey = iota
	keySchoolID
	keyActingRole
	keyRequestID
)

// WithUserID returns a copy of ctx carrying the authenticated user id.
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, keyUserID, userID)
}

// UserID returns the authenticated user id, or "" if unauthenticated.
func UserID(ctx context.Context) string { return str(ctx, keyUserID) }

// WithSchoolID returns a copy of ctx carrying the resolved tenant id.
func WithSchoolID(ctx context.Context, schoolID string) context.Context {
	return context.WithValue(ctx, keySchoolID, schoolID)
}

// SchoolID returns the resolved tenant id, or "" if no tenant context.
func SchoolID(ctx context.Context) string { return str(ctx, keySchoolID) }

// WithActingRole returns a copy of ctx carrying the acting role (ADR-011).
func WithActingRole(ctx context.Context, role Role) context.Context {
	return context.WithValue(ctx, keyActingRole, role)
}

// ActingRole returns the acting role for the current request.
func ActingRole(ctx context.Context) Role {
	if v, ok := ctx.Value(keyActingRole).(Role); ok {
		return v
	}
	return ""
}

// WithRequestID returns a copy of ctx carrying the request id.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyRequestID, id)
}

// RequestID returns the request id, or "" if not set.
func RequestID(ctx context.Context) string { return str(ctx, keyRequestID) }

func str(ctx context.Context, k ctxKey) string {
	if v, ok := ctx.Value(k).(string); ok {
		return v
	}
	return ""
}
