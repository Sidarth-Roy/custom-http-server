package router_test

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "os"
    "strings"
    "testing"

    "example.com/ginapp/internal/config"
    "example.com/ginapp/internal/logger"
    "example.com/ginapp/internal/router"

    "github.com/stretchr/testify/require"
)

func init() {
    // Disable tracing for tests
    os.Setenv("OTEL_SDK_DISABLED", "true")
    _ = logger.Init()
}

// Tests router-level behavior such as 404 response body shape.
// Accepts case variations in the error message.
func TestNoRouteReturnsJSON404(t *testing.T) {
    cfg := &config.Config{
        Port:                  ":0",
        AuthToken:             "",
        RateLimitPerSecond:    1000,
        RateLimitBurst:        1000,
        RequestTimeoutSeconds: 5,
        DBPath:                ":memory:",
    }
    r := router.New(cfg)

    req := httptest.NewRequest("GET", "/does-not-exist", nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    require.Equal(t, http.StatusNotFound, w.Code)

    var body map[string]string
    require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
    errVal, ok := body["error"]
    require.True(t, ok, "response should contain 'error' field")
    require.True(t, strings.EqualFold(errVal, "not found"), "expected error to be 'not found' (case-insensitive), got: %q", errVal)
}