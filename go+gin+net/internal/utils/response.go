package utils

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// JSON wraps c.JSON to enforce a consistent shape
func JSON(c *gin.Context, status int, body interface{}) {
	// You can add envelopes here { "data": ..., "meta": {...} } if desired.
	c.JSON(status, body)
}

// JSONErr standard error response helper
func JSONErr(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

// NoContent convenience
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}
