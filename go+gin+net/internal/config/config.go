package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port                   string
	GracefulTimeoutSeconds int
	AuthToken              string
	RateLimitPerSecond     float64
	RateLimitBurst         int
	RequestTimeoutSeconds  int
	DBPath                 string
}

func LoadFromEnv() *Config {
	// Helper to read ints with defaults.
	atoi := func(key string, def int) int {
		if v := os.Getenv(key); v != "" {
			if i, err := strconv.Atoi(v); err == nil {
				return i
			}
		}
		return def
	}
	atof := func(key string, def float64) float64 {
		if v := os.Getenv(key); v != "" {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				return f
			}
		}
		return def
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data.db"
	}

	return &Config{
		Port:                   ":" + port,
		GracefulTimeoutSeconds: atoi("GRACEFUL_TIMEOUT_SECONDS", 5),
		AuthToken:              os.Getenv("AUTH_TOKEN"),
		RateLimitPerSecond:     atof("RATE_LIMIT_PER_SECOND", 5),
		RateLimitBurst:         atoi("RATE_LIMIT_BURST", 10),
		RequestTimeoutSeconds:  atoi("REQUEST_TIMEOUT_SECONDS", 10),
		DBPath:                 dbPath,
	}
}
