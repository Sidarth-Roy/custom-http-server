package router

import (
	"log"
	"time"

	"example.com/ginapp/internal/config"
	"example.com/ginapp/internal/handlers"
	"example.com/ginapp/internal/logger"
	"example.com/ginapp/internal/middleware"
	"example.com/ginapp/internal/store"
	// "example.com/ginapp/internal/tracing"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func New(cfg *config.Config) *gin.Engine {
	l := logger.Get()
	l.Info("initializing router", 
		zap.String("db_path", cfg.DBPath),
		zap.Float64("rate_limit", cfg.RateLimitPerSecond),
		zap.Int("timeout_seconds", cfg.RequestTimeoutSeconds),
	)
	r := gin.New()

	// Built-in recovery with stack trace logging
	r.Use(gin.Recovery())

	// Custom logging middleware (structured simple).
	r.Use(middleware.Logging())

	// Gzip compression for responses.
	l.Debug("enabling gzip compression")
	r.Use(gzip.Gzip(gzip.DefaultCompression))

	// CORS middleware using gin-contrib cors with sensible defaults.
	l.Debug("configuring CORS policy", zap.Strings("allowed_origins", []string{"*"}))
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Rate limiting per-IP
	r.Use(middleware.RateLimit(cfg.RateLimitPerSecond, cfg.RateLimitBurst))

	// Request timeout
	r.Use(middleware.TimeoutMiddleware(cfg.RequestTimeoutSeconds))

	// Initialize the sqlite store and inject into handlers
	dbStore, err := store.NewSQLite(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	l.Info("database connection established")
	// Optional: ensure the DB is closed on program exit (server.New/signal handlers handle it)
	// Create handler with store dependency
	h := handlers.New(dbStore)

	// Public static content
	r.Static("/static", "./assets/static")

	// API routes
	api := r.Group("/api")
	{
		l.Debug("registering public routes")
		// Public route
		api.GET("/ping", h.Ping)

		// Users routes require basic auth middleware
		users := api.Group("/users")
		users.Use(middleware.Auth(cfg.AuthToken))
		{
			l.Debug("registering authenticated user routes")
			users.GET("", h.ListUsers)         // /api/users
			users.POST("", h.CreateUser)       // /api/users
			users.GET("/:id", h.GetUserByID)   // /api/users/:id
			users.PUT("/:id", h.UpdateUser)    // /api/users/:id
			users.DELETE("/:id", h.DeleteUser) // /api/users/:id
		}
	}

	// 404 handler
	r.NoRoute(func(c *gin.Context) {
		l.Warn("404 route accessed", 
			zap.String("path", c.Request.URL.Path),
			zap.String("ip", c.ClientIP()),
		)
		c.JSON(404, gin.H{"error": "Not found"})
	})
	l.Info("router initialization complete")
	return r
}