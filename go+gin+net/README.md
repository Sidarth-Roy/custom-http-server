# Gin App — README

Production-ready HTTP server built with Go + Gin, featuring structured logging, distributed tracing, SQLite persistence, and comprehensive middleware.

## Prerequisites
- Go 1.20+ installed (macOS: `brew install go` or download from golang.org)
- git (optional)

## Quick start (macOS)
1. Fetch dependencies:
   ```
   go mod tidy
   ```
2. Create env file from example:
   ```
   cp .env.example .env
   ```
   Or set environment variables directly (see "Configuration" below).
3. Run the server:
   ```
   go run ./cmd/server
   ```
   Open `http://localhost:8080/api/ping` to verify.

4. Run tests:
   ```
   go test ./...
   ```

## Configuration (.env)
The application reads configuration from environment variables. Example values are provided in `.env.example`. Key variables:

- **PORT** — TCP port to bind (default `8080`)
- **DB_PATH** — SQLite database file path (default `./data.db`)
- **GRACEFUL_TIMEOUT_SECONDS** — graceful shutdown wait (default `5`)
- **AUTH_TOKEN** — Bearer token for protected routes (empty = auth disabled)
- **RATE_LIMIT_PER_SECOND** — per-IP rate limit (float, default `5`)
- **RATE_LIMIT_BURST** — rate limiter burst capacity (default `10`)
- **REQUEST_TIMEOUT_SECONDS** — per-request timeout (default `10`)

Production settings:
```bash
export GIN_MODE=release
export OTEL_SDK_DISABLED=false  # Enable tracing in production
```

## Production-Grade HTTP Server Architecture

### Industry Standard HTTP Server Workflow

```mermaid
graph TB
    Client[Client Request] --> LB[Load Balancer/Reverse Proxy]
    LB --> TLS[TLS Termination]
    TLS --> WAF[Web Application Firewall]
    WAF --> RL[Rate Limiter]
    RL --> Auth[Authentication]
    Auth --> Val[Request Validation]
    Val --> Log[Logging & Tracing]
    Log --> BL[Business Logic]
    BL --> DB[(Database)]
    BL --> Cache[(Cache Layer)]
    BL --> Queue[(Message Queue)]
    BL --> Response[HTTP Response]
    Response --> Monitor[Metrics & Monitoring]
```

### How This Server Fits Industry Standards

#### ✅ **Request Lifecycle Implementation**

```go
// 1. TLS/HTTP Handling (net/http.Server)
srv := &http.Server{
    Addr:    cfg.Port,
    Handler: ginEngine, // Gin router handles HTTP protocol parsing
}

// 2. Middleware Pipeline (Production Order)
r.Use(gin.Recovery())           // Panic recovery
r.Use(otelgin.Middleware())     // Distributed tracing
r.Use(middleware.Logging())     // Structured logging
r.Use(gzip.Gzip())             // Response compression
r.Use(cors.New())              // CORS handling
r.Use(middleware.RateLimit())   // Per-IP rate limiting
r.Use(middleware.TimeoutMiddleware()) // Request timeouts
r.Use(middleware.Auth())        // Authentication

// 3. Business Logic (Clean Architecture)
handlers := handlers.New(store) // Dependency injection
```

#### ✅ **Production Components Implemented**

|--------------------------------------------------------------------------------------------|
|       Component       |         Implementation            |        Industry Standard       |
|-----------------------|-----------------------------------|--------------------------------|
| **HTTP Protocol**     | Gin framework + net/http          | ✅ HTTP/1.1, HTTP/2 support    |
| **Routing**           | Gin router with path parameters   | ✅ RESTful API patterns        |
| **Middleware**        | Composable middleware chain       | ✅ Request/response processing |
| **Authentication**    | Bearer token middleware           | ✅ Extensible auth pattern     |
| **Rate Limiting**     | golang.org/x/time/rate            | ✅ Per-IP protection           |
| **Logging**           | Structured logging (zap)          | ✅ JSON logs, log levels       |
| **Tracing**           | OpenTelemetry integration         | ✅ Distributed tracing         |
| **Database**          | GORM ORM with SQLite              | ✅ Repository pattern          |
| **Configuration**     | Environment variables             | ✅ 12-factor app compliance    |
| **Graceful Shutdown** | Signal handling + timeouts        | ✅ Zero-downtime deployments   |
| **Testing**           | Unit + integration tests          | ✅ Test automation             |
|--------------------------------------------------------------------------------------------|

## Project layout
```
├── cmd/
│   └── server/main.go              # Server bootstrap, graceful shutdown
├── internal/
│   ├── config/config.go            # Environment configuration
│   ├── handlers/users.go           # HTTP handlers with dependency injection
│   ├── logger/logger.go            # Structured logging (zap)
│   ├── middleware/                 # Custom middleware
│   │   ├── auth.go                 # Bearer token authentication
│   │   ├── logging.go              # Request logging with zap
│   │   ├── ratelimit.go            # Per-IP rate limiting
│   │   └── timeout.go              # Request timeout handling
│   ├── models/user.go              # Database models (GORM)
│   ├── router/router.go            # Route definitions and middleware wiring
│   ├── server/server.go            # HTTP server wrapper
│   ├── store/user.go               # Database interface and SQLite implementation
│   ├── tracing/tracer.go           # OpenTelemetry tracing setup
│   └── utils/response.go           # JSON response helpers
├── test/integration_test.go        # Integration tests
├── assets/static/                  # Static file serving
├── .env.example                    # Environment variables template
└── README.md
```

## HTTP Server Development Phases - COMPLETED

### ✅ Phase 2: HTTP Protocol Parsing (Days 3-4)
**What was built:**
- **HTTP Request Line**: Gin framework automatically parses method, path, HTTP version
- **Headers Processing**: `c.GetHeader()`, `c.Request.Header` access patterns
- **Request Body**: JSON binding via `c.ShouldBindJSON()` in handlers
- **Response Structure**: Standardized response helpers in `utils/response.go`
- **Status Codes**: Proper HTTP status codes (200, 201, 400, 404, 500) throughout
- **Testing**: Comprehensive curl examples and automated tests

```go
// Example: HTTP parsing handled by Gin + our helpers
func (h *Handler) CreateUser(c *gin.Context) {
    var user models.User
    if err := c.ShouldBindJSON(&user); err != nil {
        utils.JSONErr(c, http.StatusBadRequest, "invalid body")
        return
    }
    utils.JSON(c, http.StatusCreated, user)
}
```

### ✅ Phase 3: Request Router (Days 5-6)
**What was built:**
- **Path Routing**: RESTful routes with exact matching (`/api/users`, `/api/users/:id`)
- **HTTP Methods**: Full CRUD support (GET, POST, PUT, DELETE)
- **URL Parameters**: Dynamic path extraction `c.Param("id")`
- **Handler Signature**: Clean, testable handler functions with dependency injection
- **404 Handling**: Custom 404 responses via `r.NoRoute()`
- **Query Parameters**: Filter support with `c.Query("q")`

```go
// Example: Advanced routing with parameters
users.GET("/:id", h.GetUserByID)        // /api/users/123
users.GET("", h.ListUsers)              // /api/users?q=john
```

### ✅ Phase 4: Response Handling (Days 7-8)
**What was built:**
- **JSON Helpers**: Consistent response formatting in `utils/response.go`
- **Static Files**: Asset serving via `r.Static("/static", "./assets/static")`
- **Content-Type**: Automatic + manual header management
- **Status Helpers**: Comprehensive HTTP status code handling
- **Header Manipulation**: Cookie setting, custom headers support
- **Error Responses**: Standardized error response format

```go
// Example: Response handling patterns
utils.JSON(c, http.StatusOK, users)           // Success response
utils.JSONErr(c, http.StatusNotFound, "user not found") // Error response
c.SetCookie("session", value, 3600, "/", "", false, true) // Cookie support
```

### ✅ Phase 5: Middleware System (Days 9-10)
**What was built:**
- **Middleware Pattern**: Gin's middleware interface implementation
- **Structured Logging**: Zap-based request logging with correlation IDs
- **CORS**: Production-ready CORS via gin-contrib/cors
- **Authentication**: Token-based auth middleware with header/query support
- **Timeout Protection**: Per-request timeout handling with context
- **Recovery**: Panic recovery with stack trace logging

```go
// Example: Middleware pipeline
r.Use(gin.Recovery())                    // Panic recovery
r.Use(otelgin.Middleware("gin-app"))     // Tracing
r.Use(middleware.Logging())              // Structured logging
r.Use(middleware.RateLimit(5, 10))       // Rate limiting
r.Use(middleware.Auth(cfg.AuthToken))    // Authentication
```

### ✅ Phase 6: Advanced Features (Days 11-14)
**What was built:**
- **Concurrency**: Gin handles goroutines per request automatically
- **Keep-Alive**: HTTP/1.1 persistent connections via net/http.Server
- **Compression**: gzip middleware for response compression
- **Rate Limiting**: Per-IP rate limiting with token bucket algorithm
- **Graceful Shutdown**: Signal handling with configurable timeout
- **Configuration**: Environment-based config with validation

```go
// Example: Graceful shutdown implementation
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit

timeout := time.Duration(cfg.GracefulTimeoutSeconds) * time.Second
ctx, cancel := context.WithTimeout(context.Background(), timeout)
defer cancel()
srv.Shutdown(ctx)
```

## Features implemented

### Core HTTP Server
- ✅ HTTP request/response handling with proper status codes
- ✅ RESTful routing with path parameters (`/users/:id`)
- ✅ Query parameter support (`?q=filter`)
- ✅ JSON request/response handling
- ✅ Static file serving
- ✅ Cookie support

### Middleware & Security
- ✅ Structured logging with OpenTelemetry tracing
- ✅ CORS with configurable origins
- ✅ Rate limiting per IP address
- ✅ Bearer token authentication
- ✅ Request timeout protection
- ✅ Panic recovery with stack traces
- ✅ Gzip compression

### Database & Persistence
- ✅ SQLite database with GORM ORM
- ✅ Database migrations (auto-migrate)
- ✅ Repository pattern with dependency injection
- ✅ Connection pooling and lifecycle management

### Production Features
- ✅ Graceful shutdown with signal handling
- ✅ Environment-based configuration
- ✅ Structured logging (zap) with log levels
- ✅ Distributed tracing (OpenTelemetry)
- ✅ Connection keep-alive and HTTP/2 support
- ✅ Concurrent request handling

### Testing & Quality
- ✅ Unit tests for handlers and middleware
- ✅ Integration tests with in-memory database
- ✅ Table-driven test patterns
- ✅ Test isolation and cleanup
- ✅ Code coverage and static analysis ready

## Production Readiness Assessment

### ✅ **What This Server Achieves (Industry Standards)**

1. **Scalability**
   - Concurrent request handling via goroutines
   - Connection pooling and keep-alive
   - Efficient memory usage patterns

2. **Reliability**
   - Graceful shutdown prevents data loss
   - Panic recovery maintains service availability
   - Request timeouts prevent resource exhaustion

3. **Observability**
   - Structured logging with correlation IDs
   - Distributed tracing for request flow
   - Metrics-ready architecture

4. **Security**
   - Rate limiting prevents abuse
   - Authentication middleware
   - Input validation and sanitization

5. **Maintainability**
   - Clean architecture with dependency injection
   - Comprehensive test coverage
   - Environment-based configuration

### 🔄 **Next Steps for Enterprise Scale**

```go
// Additional components for large-scale production:

// 1. Database scaling
PostgreSQL + read replicas
Connection pooling (pgxpool)
Database migrations (golang-migrate)

// 2. Caching layer
Redis integration
Cache-aside pattern implementation

// 3. Message queuing
RabbitMQ/Kafka integration
Async job processing

// 4. Enhanced monitoring
Prometheus metrics
Custom dashboards
Alert management

// 5. Security enhancements
JWT tokens with refresh
OAuth2/OIDC integration
API versioning
```

## API endpoints

### Public
- `GET /api/ping` — Health check
- `GET /static/*filepath` — Static file serving

### Protected (require `Authorization: Bearer <token>`)
- `GET /api/users` — List users (supports `?q=name` filter)
- `POST /api/users` — Create user
- `GET /api/users/:id` — Get user by ID
- `PUT /api/users/:id` — Update user
- `DELETE /api/users/:id` — Delete user

## Testing examples (curl)

### Health check
```bash
curl -i http://localhost:8080/api/ping
```

### Create user
```bash
curl -i -X POST `
  -H "Content-Type: application/json" `
  -H "Authorization: Bearer secret-token" `
  -d '{"id":"alice","name":"Alice Smith2"}' `
  http://localhost:8080/api/users
```

### List users
```bash
curl -i -H "Authorization: Bearer secret-token" `
  http://localhost:8080/api/users
```

### Get specific user
```bash
curl -i -H "Authorization: Bearer secret-token" \
  http://localhost:8080/api/users/alice
```

### Update user
```bash
curl -i -X PUT \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secret-token" \
  -d '{"name":"Alice Johnson"}' \
  http://localhost:8080/api/users/alice
```

### Delete user
```bash
curl -i -X DELETE \
  -H "Authorization: Bearer secret-token" \
  http://localhost:8080/api/users/alice
```

## Development workflow

### Code quality checks
```bash
# Format code
gofmt -w .

# Check for issues
go vet ./...

# Static analysis (install: go install honnef.co/go/tools/cmd/staticcheck@latest)
staticcheck ./...

# Run tests
go test ./... -v

# Run tests with coverage
go test ./... -cover
```

### Database management
```bash
# Reset database (development only)
rm -f data.db

# View database schema
sqlite3 data.db ".schema"

# View users table
sqlite3 data.db "SELECT * FROM users;"
```

## Production deployment

### Environment setup
```bash
export GIN_MODE=release
export PORT=8080
export DB_PATH=/data/app.db
export AUTH_TOKEN=your-secure-token
export RATE_LIMIT_PER_SECOND=10
export RATE_LIMIT_BURST=20
```

### Docker deployment
```bash
# Build
docker build -t gin-app .

# Run
docker run -p 8080:8080 \
  -e AUTH_TOKEN=secure-token \
  -e GIN_MODE=release \
  gin-app
```

### Security considerations
- Use TLS/HTTPS in production
- Replace simple token auth with JWT or OAuth2
- Set up proper CORS origins (not `*`)
- Configure request body size limits
- Use a reverse proxy (nginx/Traefik)
- Monitor rate limiting and adjust as needed

### Monitoring and observability
- Structured logs are JSON-formatted in release mode
- OpenTelemetry traces can be exported to Jaeger/Zipkin
- Add Prometheus metrics for production monitoring
- Set up health checks for orchestration platforms

## Dependencies

Key external dependencies:
- `github.com/gin-gonic/gin` — HTTP web framework
- `gorm.io/gorm` — ORM for database operations
- `gorm.io/driver/sqlite` — SQLite driver for GORM
- `go.uber.org/zap` — Structured logging
- `go.opentelemetry.io/otel` — Distributed tracing
- `golang.org/x/time/rate` — Rate limiting
- `github.com/stretchr/testify` — Testing assertions

This implementation demonstrates production-grade HTTP server development with Go and Gin, covering all fundamental aspects from HTTP protocol handling to advanced middleware patterns and production deployment