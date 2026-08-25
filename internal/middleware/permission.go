package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"kinderos/internal/appctx"
)

// RequireRole enforces that the resolved acting role (set by Tenant) is one of
// the allowed roles for this endpoint, per the Authorization Matrix
// (07-api.md §15). Resource-level scope checks (teacher -> assigned class,
// parent -> linked child) remain the service layer's responsibility.
func RequireRole(roles ...appctx.Role) gin.HandlerFunc {
	allowed := toSet(roles)
	return func(c *gin.Context) {
		if !allowed[appctx.ActingRole(c.Request.Context())] {
			abort(c, http.StatusForbidden, "forbidden", "Insufficient role for this action.")
			return
		}
		c.Next()
	}
}
