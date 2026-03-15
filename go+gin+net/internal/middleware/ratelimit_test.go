package middleware_test

import (
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
    "time"

    "example.com/ginapp/internal/config"
    "example.com/ginapp/internal/logger"
    "example.com/ginapp/internal/router"

    "github.com/stretchr/testify/require"
)

func init() {
    // Disable tracing for tests and use silent logger
    os.Setenv("OTEL_SDK_DISABLED", "true")
    _ = logger.Init()
}

// Tests that the rate limiter middleware enforces limits per IP.
func TestRateLimitEnforced(t *testing.T) {
    cfg := &config.Config{
        Port:                  ":0",
        AuthToken:             "", // ping doesn't require auth
        RateLimitPerSecond:    1,  // 1 req/s
        RateLimitBurst:        1,  // burst 1
        RequestTimeoutSeconds: 5,
        DBPath:                ":memory:",
    }

    r := router.New(cfg)

    req := httptest.NewRequest("GET", "/api/ping", nil)
    req.Header.Set("X-Forwarded-For", "1.2.3.4")
    w1 := httptest.NewRecorder()
    r.ServeHTTP(w1, req)
    require.Equal(t, http.StatusOK, w1.Code)

    // Immediate second request should be rate-limited
    req2 := httptest.NewRequest("GET", "/api/ping", nil)
    req2.Header.Set("X-Forwarded-For", "1.2.3.4")
    w2 := httptest.NewRecorder()
    r.ServeHTTP(w2, req2)
    require.Equal(t, http.StatusTooManyRequests, w2.Code)

    // After waiting ~1s, a new request should be allowed again.
    time.Sleep(1100 * time.Millisecond)
    req3 := httptest.NewRequest("GET", "/api/ping", nil)
    req3.Header.Set("X-Forwarded-For", "1.2.3.4")
    w3 := httptest.NewRecorder()
    r.ServeHTTP(w3, req3)
    require.Equal(t, http.StatusOK, w3.Code)
}