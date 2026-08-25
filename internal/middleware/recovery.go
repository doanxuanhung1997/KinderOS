package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"kinderos/internal/appctx"
	"kinderos/internal/httpx"
)

// Recovery converts panics into a structured 500 response and logs the stack
// with the request id for correlation.
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("panic recovered",
					slog.String("request_id", appctx.RequestID(c.Request.Context())),
					slog.Any("panic", r),
					slog.String("stack", string(debug.Stack())),
				)
				c.AbortWithStatusJSON(http.StatusInternalServerError, httpx.ErrorBody{
					Error: httpx.ErrorDetail{Code: "internal_error", Message: "Internal server error."},
				})
			}
		}()
		c.Next()
	}
}
