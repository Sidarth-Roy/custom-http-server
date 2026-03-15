package middleware

import (
	"net/http"
	"strings"

	"example.com/ginapp/internal/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Auth checks for Authorization: Bearer <token> or ?auth=token
func Auth(expectedToken string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if expectedToken == "" {
			logger.Get().Warn("auth middleware: no token configured, allowing all requests")
			c.Next()
			return
		}
		token := ""

		// header
		h := c.GetHeader("Authorization")
		if h != "" {
			logger.Get().Info("auth header found", zap.String("Authorization", h))
			if strings.HasPrefix(strings.ToLower(h), "bearer") {
				token = h[7:]
			}
		}

		// query param
		if token == "" {
			qp := c.Query("auth")
			if qp != "" {
				logger.Get().Info("auth query param found", zap.String("auth", qp))
			}
			token = qp
		}

		if token != expectedToken {
			logger.Get().Warn("unauthorized access attempt", zap.String("provided_token", token))
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		logger.Get().Info("authorized request", zap.String("token", token))
		c.Next()
	}
}
