package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/ginapp/internal/config"
	"example.com/ginapp/internal/logger"
	"example.com/ginapp/internal/router"
	"example.com/ginapp/internal/server"
	"example.com/ginapp/internal/tracing"

	"go.uber.org/zap"
	"github.com/joho/godotenv"
	"github.com/gin-gonic/gin"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

    // This overrides Gin's internal default check
    gin.SetMode(os.Getenv("GIN_MODE"))

	// Load config from env (simple).
	cfg := config.LoadFromEnv()
	// Initialize structured logger
	if err := logger.Init(); err != nil {
		log.Fatalf("logger init failed: %v", err)
	}
	// Ensure buffered logs are flushed on exit.
	defer func() {
		_ = logger.Sync()
	}()

	// Initialize tracing with stdout exporter; returns shutdown function.
	ctx := context.Background()
	shutdownTracer, err := tracing.InitTracer(ctx, "gin-app")
	if err != nil {
		logger.Get().Error("tracer init failed", zap.Error(err))
	} else {
		// ensure tracer is shutdown during graceful exit
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = shutdownTracer(shutdownCtx)
		}()
	}

	// Build Gin engine with routes and middleware.
	r := router.New(cfg)

	// Create http.Server for graceful shutdown.
	srv := server.NewHTTPServer(r, cfg)

	// Start server in background.
	go func() {
		logger.Get().Info("starting server", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Get().Fatal("listen failed", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Get().Info("shutting down server...")

	timeout := time.Duration(cfg.GracefulTimeoutSeconds) * time.Second
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Get().Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Get().Info("server exiting")
}
