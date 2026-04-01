package server

import (
	"context"
	"errors"
	"time"

	"golang.org/x/sync/errgroup"
)

const defaultShutdownTimeout = 5 * time.Second

// Server defines the lifecycle contract of a managed service.
type Server interface {
	// Start launches the service and blocks until it exits or fails.
	Start(ctx context.Context) error

	// Stop requests a graceful shutdown of the service.
	Stop(ctx context.Context) error
}

// Manager coordinates the lifecycle of multiple servers.
type Manager struct {
	servers         []Server
	shutdownTimeout time.Duration
}

// New returns a new Manager with the provided servers.
// If shutdownTimeout is not positive, a default timeout is used.
func New(shutdownTimeout time.Duration, servers ...Server) *Manager {
	if shutdownTimeout <= 0 {
		shutdownTimeout = defaultShutdownTimeout
	}

	return &Manager{
		servers:         servers,
		shutdownTimeout: shutdownTimeout,
	}
}

// Run launches all servers and blocks until the context is canceled or a
// server returns an error. It then performs a concurrent graceful shutdown
// of all servers within the configured timeout.
func (m *Manager) Run(ctx context.Context) error {
	if len(m.servers) == 0 {
		return nil
	}

	startGroup, startCtx := errgroup.WithContext(ctx)

	for _, srv := range m.servers {
		startGroup.Go(func() error {
			return srv.Start(startCtx)
		})
	}

	<-startCtx.Done()

	stopCtx, cancel := context.WithTimeout(context.Background(), m.shutdownTimeout)
	defer cancel()

	var stopGroup errgroup.Group
	for _, srv := range m.servers {
		stopGroup.Go(func() error {
			return srv.Stop(stopCtx)
		})
	}

	return errors.Join(startGroup.Wait(), stopGroup.Wait())
}
