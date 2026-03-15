package test

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "os"
    // "strings"
    "testing"

    "example.com/ginapp/internal/config"
    "example.com/ginapp/internal/logger"
    "example.com/ginapp/internal/router"

    "github.com/stretchr/testify/require"
)

func init() {
    // Disable tracing and use silent logger for integration tests
    os.Setenv("OTEL_SDK_DISABLED", "true")
    _ = logger.Init()
}

// Integration test that exercises ping and static endpoints.
// Uses in-memory DB and tolerates missing static files.
func TestIntegrationPingAndStatic(t *testing.T) {
    cfg := &config.Config{
        Port:                  ":0",
        AuthToken:             "itoken",
        RateLimitPerSecond:    1000,
        RateLimitBurst:        1000,
        RequestTimeoutSeconds: 5,
        DBPath:                ":memory:",
    }
    r := router.New(cfg)

    // Ping
    req := httptest.NewRequest("GET", "/api/ping", nil)
    req.Header.Set("X-Forwarded-For", "127.0.0.1")
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    require.Equal(t, http.StatusOK, w.Code)
    var body map[string]string
    require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
    require.Equal(t, "pong", body["message"])

    // Static file check: accept either 200 (and verify content) or 404 (file not present)
    req2 := httptest.NewRequest("GET", "/static/index.html", nil)
    w2 := httptest.NewRecorder()
    r.ServeHTTP(w2, req2)
    if w2.Code == http.StatusOK {
        require.Contains(t, w2.Body.String(), "Gin App Static")
    } else {
        require.Equal(t, http.StatusNotFound, w2.Code)
    }
}