package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"kinderos/internal/appctx"
)

// HeaderSchoolID selects the tenant; HeaderActingRole optionally selects the
// acting role when a user holds several roles in the same school (ADR-011).
const (
	HeaderSchoolID   = "X-School-Id"
	HeaderActingRole = "X-Acting-Role"
)

// MembershipResolver returns the roles a user holds in a school. Implemented by
// the identity/school-membership module over school_users. The tenant is NEVER
// trusted from the client body — membership is verified server-side (ADR-011).
type MembershipResolver interface {
	Roles(ctx context.Context, userID, schoolID string) ([]appctx.Role, error)
}

// Tenant resolves (school_id, acting_role) for the request:
//  1. school_id from X-School-Id, verified against membership;
//  2. acting_role from X-Acting-Role if present and held, else the highest
//     privilege role the user holds in that school.
//
// allowActingRoles constrains which roles this API group may act as — web
// groups pass {owner, admin}; mobile groups pass {teacher, parent}.
func Tenant(resolver MembershipResolver, allowActingRoles ...appctx.Role) gin.HandlerFunc {
	allowed := toSet(allowActingRoles)
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		schoolID := c.GetHeader(HeaderSchoolID)
		if schoolID == "" {
			abort(c, http.StatusBadRequest, "validation_error", "Missing X-School-Id.")
			return
		}

		roles, err := resolver.Roles(ctx, appctx.UserID(ctx), schoolID)
		if err != nil || len(roles) == 0 {
			abort(c, http.StatusForbidden, "forbidden", "User is not a member of this school.")
			return
		}

		acting, ok := pickActingRole(roles, c.GetHeader(HeaderActingRole), allowed)
		if !ok {
			abort(c, http.StatusForbidden, "forbidden", "No permitted acting role for this API.")
			return
		}

		ctx = appctx.WithSchoolID(ctx, schoolID)
		ctx = appctx.WithActingRole(ctx, acting)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// rolePriority orders roles from most to least privileged for default selection.
var rolePriority = []appctx.Role{
	appctx.RoleOwner, appctx.RoleAdmin, appctx.RoleTeacher, appctx.RoleParent,
}

func pickActingRole(held []appctx.Role, requested string, allowed map[appctx.Role]bool) (appctx.Role, bool) {
	heldSet := toSet(held)

	// Explicit request wins if the user actually holds it and the API allows it.
	if requested != "" {
		r := appctx.Role(requested)
		if heldSet[r] && permits(allowed, r) {
			return r, true
		}
		return "", false
	}

	// Otherwise pick the highest-priority role the user holds that this API allows.
	for _, r := range rolePriority {
		if heldSet[r] && permits(allowed, r) {
			return r, true
		}
	}
	return "", false
}

// permits reports whether role r is acceptable for this API group. An empty
// allow-set means "any role".
func permits(allowed map[appctx.Role]bool, r appctx.Role) bool {
	return len(allowed) == 0 || allowed[r]
}

func toSet(roles []appctx.Role) map[appctx.Role]bool {
	set := make(map[appctx.Role]bool, len(roles))
	for _, r := range roles {
		set[r] = true
	}
	return set
}
