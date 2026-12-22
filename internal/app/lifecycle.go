package app

import (
	"context"
	"log"
)

// Lifecycle manages application startup and graceful shutdown hooks.
type Lifecycle struct {
	logger *log.Logger
}

// NewLifecycle creates a Lifecycle coordinator.
func NewLifecycle(logger *log.Logger) *Lifecycle {
	return &Lifecycle{logger: logger}
}

// OnStartup runs initialization tasks when the Wails application starts.
func (l *Lifecycle) OnStartup(_ context.Context) {
	if l.logger != nil {
		l.logger.Println("Overtune application started")
	}
}

// OnShutdown cleans up resources before the application exits.
func (l *Lifecycle) OnShutdown() {
	if l.logger != nil {
		l.logger.Println("Overtune application shutting down")
	}
}
