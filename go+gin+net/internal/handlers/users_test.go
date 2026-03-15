package handlers_test

import (
    "bytes"
    "encoding/json"
    "io"
    "net/http"
    "net/http/httptest"
    "testing"

    "example.com/ginapp/internal/config"
    "example.com/ginapp/internal/logger"
    "example.com/ginapp/internal/router"

    "github.com/stretchr/testify/require"
    "go.uber.org/zap"
)

func init() {
    // Initialize test logger (disable for clean test output)
    testLogger := zap.NewNop()
    if testLogger != nil {
        // Set global logger to nop for tests
        _ = logger.Init() // ignore error in tests
    }
}

// Tests for user CRUD flows using the real router and middlewares.
// Uses a test config with in-memory DB and disabled tracing.
func TestUserCRUDFlow(t *testing.T) {
    cfg := &config.Config{
        Port:                  ":0",
        AuthToken:             "test-token",
        RateLimitPerSecond:    1000, // effectively disabled for test
        RateLimitBurst:        1000,
        RequestTimeoutSeconds: 5,
        DBPath:                ":memory:", // in-memory SQLite for tests
    }

    r := router.New(cfg)

    // Helper to perform requests
    do := func(method, path string, body io.Reader, auth bool) *httptest.ResponseRecorder {
        req := httptest.NewRequest(method, path, body)
        req.Header.Set("Content-Type", "application/json")
        req.Header.Set("X-Forwarded-For", "127.0.0.1")
        if auth {
            req.Header.Set("Authorization", "Bearer "+cfg.AuthToken)
        }
        w := httptest.NewRecorder()
        r.ServeHTTP(w, req)
        return w
    }

    // Create
    user := map[string]string{"id": "ut1", "name": "Tester"}
    b, _ := json.Marshal(user)
    w := do("POST", "/api/users", bytes.NewReader(b), true)
    require.Equal(t, http.StatusCreated, w.Code)

    var created map[string]interface{}
    require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
    require.Equal(t, "ut1", created["id"])
    require.Equal(t, "Tester", created["name"])

    // Get
    w = do("GET", "/api/users/ut1", nil, true)
    require.Equal(t, http.StatusOK, w.Code)
    var g map[string]interface{}
    require.NoError(t, json.Unmarshal(w.Body.Bytes(), &g))
    require.Equal(t, "ut1", g["id"])

    // List with query
    w = do("GET", "/api/users?q=Tester", nil, true)
    require.Equal(t, http.StatusOK, w.Code)

    // Update
    upd := map[string]string{"name": "TesterUpdated"}
    ub, _ := json.Marshal(upd)
    w = do("PUT", "/api/users/ut1", bytes.NewReader(ub), true)
    require.Equal(t, http.StatusOK, w.Code)
    var u map[string]interface{}
    require.NoError(t, json.Unmarshal(w.Body.Bytes(), &u))
    require.Equal(t, "TesterUpdated", u["name"])

    // Delete
    w = do("DELETE", "/api/users/ut1", nil, true)
    require.Equal(t, http.StatusNoContent, w.Code)

    // Confirm deletion
    w = do("GET", "/api/users/ut1", nil, true)
    require.Equal(t, http.StatusNotFound, w.Code)
}