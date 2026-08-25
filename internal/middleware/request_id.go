// Package middleware holds the Gin middleware chain. The canonical order is
// RequestID -> Recovery -> Logger -> Auth -> Tenant -> Permission
// (saas-backend-architecture.md §21).
package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"kinderos/internal/appctx"
)

// HeaderRequestID is the inbound/outbound correlation header.
const HeaderRequestID = "X-Request-Id"

// RequestID ensures every request has a correlation id, propagated into the
// request context and echoed back on the response.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(HeaderRequestID)
		if id == "" {
			id = uuid.NewString()
		}
		c.Header(HeaderRequestID, id)
		c.Request = c.Request.WithContext(appctx.WithRequestID(c.Request.Context(), id))
		c.Next()
	}
}
