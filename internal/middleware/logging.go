package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"kinderos/internal/appctx"
)

// Logger emits one structured log line per request. Per 08-system-design.md §13
// it logs ids and metadata only — never private content (child/health/payment
// data).
func Logger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		ctx := c.Request.Context()
		logger.Info("http_request",
			slog.String("request_id", appctx.RequestID(ctx)),
			slog.String("method", c.Request.Method),
			slog.String("path", c.FullPath()),
			slog.Int("status", c.Writer.Status()),
			slog.Duration("latency", time.Since(start)),
			slog.String("school_id", appctx.SchoolID(ctx)),
			slog.String("acting_role", string(appctx.ActingRole(ctx))),
		)
	}
}
