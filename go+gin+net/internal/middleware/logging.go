package middleware

import (
    "log"
    "time"

    "example.com/ginapp/internal/logger"

    "github.com/gin-gonic/gin"
)

// Logging logs basic request info and latency.
// Replace with structured logger (zap/logrus) in real apps.
// func Logging() gin.HandlerFunc {
//     return func(c *gin.Context) {
//         start := time.Now()
//         path := c.Request.URL.Path
//         method := c.Request.Method
//         c.Next()
//         latency := time.Since(start)
//         status := c.Writer.Status()
//         log.Printf("%s %s %d %s\n", method, path, status, latency)
//     }
// }

// Logging logs structured request info using the global zap logger.
// We keep the middleware lightweight and non-blocking.
func Logging() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        latency := time.Since(start)

        // Check if zap logger is initialized
        l := logger.Get()
        if l == nil {
            // Fallback to standard log for tests
            log.Printf("%s %s %d %s", c.Request.Method, c.Request.URL.Path, c.Writer.Status(), latency)
            return
        }

        // Use structured logging when available
        sugar := l.Sugar()
        sugar.Infow("http_request",
            "method", c.Request.Method,
            "path", c.Request.URL.Path,
            "status", c.Writer.Status(),
            "latency_ms", latency.Milliseconds(),
            "client_ip", c.ClientIP(),
        )
    }
}