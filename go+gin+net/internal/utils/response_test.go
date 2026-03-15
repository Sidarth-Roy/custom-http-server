package utils_test

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "os"
    "testing"

    "example.com/ginapp/internal/logger"
    "example.com/ginapp/internal/utils"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/require"
)

func init() {
    os.Setenv("OTEL_SDK_DISABLED", "true")
    _ = logger.Init()
}

// Ensures the JSON helpers produce the expected HTTP response codes/bodies.
func TestJSONHelpers(t *testing.T) {
    gin.SetMode(gin.TestMode)
    w := httptest.NewRecorder()
    c, _ := gin.CreateTestContext(w)

    // Test JSON wrapper
    utils.JSON(c, http.StatusOK, gin.H{"hello": "world"})
    require.Equal(t, http.StatusOK, w.Code)
    var d map[string]string
    require.NoError(t, json.Unmarshal(w.Body.Bytes(), &d))
    require.Equal(t, "world", d["hello"])

    // Reset recorder
    w = httptest.NewRecorder()
    c, _ = gin.CreateTestContext(w)

    // Test JSONErr wrapper
    utils.JSONErr(c, http.StatusBadRequest, "oops")
    require.Equal(t, http.StatusBadRequest, w.Code)
    var e map[string]string
    require.NoError(t, json.Unmarshal(w.Body.Bytes(), &e))
    require.Equal(t, "oops", e["error"])
}