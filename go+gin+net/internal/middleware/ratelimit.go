package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"example.com/ginapp/internal/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// simple ip -> limiter store
type client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var clients = make(map[string]*client)
var mu sync.Mutex

// RateLimit creates middleware that limits requests per second with burst.
func RateLimit(rps float64, burst int) gin.HandlerFunc {
	// background cleanup goroutine
	go func() {
		logger.Get().Info("starting rate limiter cleanup goroutine", zap.Float64("rps", rps), zap.Int("burst", burst))
		for {
			time.Sleep(time.Minute)
			mu.Lock()
			initialCount := len(clients)
			for ip, c := range clients {
				if time.Since(c.lastSeen) > 3*time.Minute {
					delete(clients, ip)
				}
			}
			finalCount := len(clients)
			mu.Unlock()
			if initialCount != finalCount {
				logger.Get().Debug("rate limiter cleanup finished",
					zap.Int("removed", initialCount-finalCount),
					zap.Int("remaining", finalCount))
			}
		}
	}()

	return func(c *gin.Context) {
		ip := clientIP(c)
		logger.Get().Info("client IP", zap.String("ip", ip))
		mu.Lock()
		cl, exists := clients[ip]
		if !exists {
			logger.Get().Info("creating new rate limiter for client", zap.String("ip", ip), zap.Float64("rps", rps))
			cl = &client{limiter: rate.NewLimiter(rate.Limit(rps), burst), lastSeen: time.Now()}
			clients[ip] = cl
		} else {
            // Optional: Debug log for returning clients (keep it Debug to avoid log flooding)
            logger.Get().Debug("existing client found", zap.String("ip", ip))
        }
		cl.lastSeen = time.Now()
		mu.Unlock()

		if !cl.limiter.Allow() {
			logger.Get().Warn("rate limit exceeded", 
				zap.String("ip", ip),
				zap.Float64("rps", rps),
				zap.String("path", c.Request.URL.Path))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		logger.Get().Info("rate limit allowed", zap.String("ip", ip))
		c.Next()
	}
}

func clientIP(c *gin.Context) string {
	// Respect X-Forwarded-For
	if fwd := c.GetHeader("X-Forwarded-For"); fwd != "" {
		logger.Get().Info("X-Forwarded-For header used for client IP", zap.String("X-Forwarded-For", fwd))
		return fwd
	}
	ip, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		logger.Get().Warn("failed to split host port for client IP", zap.Error(err), zap.String("RemoteAddr", c.Request.RemoteAddr))
		return c.Request.RemoteAddr
	}
	logger.Get().Info("RemoteAddr used for client IP", zap.String("ip", ip))
	return ip
}
