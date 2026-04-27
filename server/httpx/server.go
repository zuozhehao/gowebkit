package httpx

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
)

// Option configures a Server instance.
type Option func(*Server)

// Server represents an HTTP server wrapping an Echo engine.
type Server struct {
	*echo.Echo
	httpServer *http.Server
}

// New returns a new Server configured to listen on the provided address.
func New(addr string, opts ...Option) *Server {
	e := echo.New()

	s := &Server{
		Echo: e,
		httpServer: &http.Server{
			Addr:    addr,
			Handler: e,
		},
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

// Start runs the HTTP listener and blocks until it is shut down or fails.
// It returns nil upon a graceful shutdown.
func (s *Server) Start(_ context.Context) error {
	if err := s.httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Stop initiates a graceful shutdown without interrupting active connections.
func (s *Server) Stop(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// ---------------------------------------------------------------------------
// Built-in Option Helpers
// ---------------------------------------------------------------------------

// WithMiddleware applies global middleware to the server.
func WithMiddleware(middleware ...echo.MiddlewareFunc) Option {
	return func(s *Server) {
		s.Echo.Use(middleware...)
	}
}

// WithValidator sets the request payload validator.
func WithValidator(validator echo.Validator) Option {
	return func(s *Server) {
		s.Echo.Validator = validator
	}
}

// WithRenderer sets the HTML template renderer.
func WithRenderer(renderer echo.Renderer) Option {
	return func(s *Server) {
		s.Echo.Renderer = renderer
	}
}

// WithErrorHandler overrides the default HTTP error handler.
func WithErrorHandler(handler echo.HTTPErrorHandler) Option {
	return func(s *Server) {
		s.Echo.HTTPErrorHandler = handler
	}
}

// WithStatic registers a route to serve static assets from a string path or fs.FS.
func WithStatic(prefix string, source any, middleware ...echo.MiddlewareFunc) Option {
	return func(s *Server) {
		switch v := source.(type) {
		case string:
			s.Echo.Static(prefix, v, middleware...)
		case fs.FS:
			s.Echo.StaticFS(prefix, v, middleware...)
		default:
			panic(fmt.Sprintf("httpx: WithStatic unsupported source type %T", v))
		}
	}
}

// WithLogger sets the underlying logger used by the Echo instance.
func WithLogger(logger *slog.Logger) Option {
	return func(s *Server) {
		s.Echo.Logger = logger
	}
}
