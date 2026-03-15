package logger

import (
	"os"

	"go.uber.org/zap"
)

// pkg-level logger instance
var log *zap.Logger

// Init initializes the global logger. It chooses development or production presets depending on the GIN_MODE env var (release -> production, otherwise development).
// Call Sync() before exit to flush logs.
func Init() error {
	mode := os.Getenv("GIN_MODE")
	var l *zap.Logger
	var err error
	if mode == "release" {
		l, err = zap.NewProduction()
	} else {
		l, err = zap.NewDevelopment()
	}
	if err != nil {
		return err
	}
	log = l
	return nil
}

// Get returns the global zap.Logger. Ensure Init() was called.
func Get() *zap.Logger {
	return log
}

// Sync flushes any buffered log enteries
func Sync() error {
	if log == nil {
		return nil
	}
	return log.Sync()
}
