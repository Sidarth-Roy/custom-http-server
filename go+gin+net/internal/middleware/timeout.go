package middleware

import (
	"context"
	"time"
	"net/http"

	"example.com/ginapp/internal/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// TimeoutMiddleware applies a per-request timeout (seconds).
func TimeoutMiddleware(seconds int) gin.HandlerFunc {
	return func(c *gin.Context) {
		if seconds <= 0 {
			logger.Get().Info("timeout middleware disabled (seconds <= 0)")
			c.Next()
			return
		}
		logger.Get().Info("timeout middleware enabled", zap.Int("seconds", seconds))

		// Track start time and path for better debugging
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery
		ctx, cancel := context.WithTimeout(c.Request.Context(), time.Duration(seconds)*time.Second)
		defer func() {
			cancel()
			// Check why the context was closed
			if ctx.Err() == context.DeadlineExceeded {
				logger.Get().Error("request timed out",
					zap.String("path", path),
					zap.String("query", query),
					zap.Duration("elapsed", time.Since(start)),
					zap.Int("limit_seconds", seconds),
				)
			} else {
				logger.Get().Debug("request context cleared", 
					zap.String("path", path),
					zap.Duration("elapsed", time.Since(start)),
				)
			}
		}()
		c.Request = c.Request.WithContext(ctx)

		// Create a channel to catch if the timeout happens while Next() is running
		// Gin doesn't natively halt middleware execution on context timeout,
		// so we log the state after c.Next() returns.
		c.Next()
		// If the context timed out, Gin might have already sent a response, 
		// but we log it here to ensure visibility in the traces.
		if ctx.Err() == context.DeadlineExceeded {
			// If the handler didn't handle the timeout itself, we might want to ensure
			// a 504 is sent (if headers haven't been written)
			if !c.Writer.Written() {
				c.AbortWithStatusJSON(http.StatusGatewayTimeout, gin.H{"error": "request timed out"})
			}
		}
	}
}