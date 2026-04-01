package grpcx

import (
	"context"
	"net"

	"google.golang.org/grpc"
)

// Server is a gRPC server wrapper that implements the server.Server interface.
type Server struct {
	*grpc.Server
	addr string
}

// New returns a new Server configured with the provided address and options.
func New(addr string, opts ...grpc.ServerOption) *Server {
	return &Server{
		addr:   addr,
		Server: grpc.NewServer(opts...),
	}
}

// Start runs the gRPC server's listener and blocks until the server is stopped or fails.
func (s *Server) Start(_ context.Context) error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}

	// s.Server.Serve(lis) returns nil when GracefulStop or Stop is called.
	return s.Server.Serve(lis)
}

// Stop performs a graceful shutdown of the gRPC server.
// It falls back to a hard stop if the provided context expires.
func (s *Server) Stop(ctx context.Context) error {
	stopped := make(chan struct{})

	go func() {
		// GracefulStop waits for all RPCs to finish.
		s.Server.GracefulStop()
		close(stopped)
	}()

	select {
	case <-ctx.Done():
		// Force stop if the graceful period exceeds the context deadline.
		s.Server.Stop()
		return ctx.Err()
	case <-stopped:
		return nil
	}
}
