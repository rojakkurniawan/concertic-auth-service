package httpserver

import (
	"net"
	"time"
)

// Option configures a Server.
type Option func(*Server)

// Port sets the TCP port the HTTP server listens on.
func Port(port string) Option {
	return func(s *Server) {
		s.address = net.JoinHostPort("", port)
	}
}

// ReadTimeout sets the maximum duration for reading an HTTP request.
func ReadTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.readTimeout = timeout
	}
}

// WriteTimeout sets the maximum duration for writing an HTTP response.
func WriteTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.writeTimeout = timeout
	}
}

// ShutdownTimeout sets the maximum duration for graceful shutdown.
func ShutdownTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.shutdownTimeout = timeout
	}
}
