package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"kinderos/internal/appctx"
	"kinderos/internal/httpx"
)

// TokenVerifier verifies an access token's signature locally and returns the
// subject (user id). Implemented by the identity module (ADR-009: no remote
// call to an identity service per request).
type TokenVerifier interface {
	Verify(token string) (userID string, err error)
}

// Auth extracts and verifies the Bearer access token, storing the user id in
// the request context. It does NOT resolve tenant/role — that is Tenant's job.
func Auth(verifier TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || token == "" {
			abort(c, http.StatusUnauthorized, "unauthenticated", "Missing bearer token.")
			return
		}
		userID, err := verifier.Verify(token)
		if err != nil {
			abort(c, http.StatusUnauthorized, "unauthenticated", "Invalid or expired token.")
			return
		}
		c.Request = c.Request.WithContext(appctx.WithUserID(c.Request.Context(), userID))
		c.Next()
	}
}

func abort(c *gin.Context, status int, code, msg string) {
	c.AbortWithStatusJSON(status, httpx.ErrorBody{Error: httpx.ErrorDetail{Code: code, Message: msg}})
}
