package server

import (
	"context"
	"fmt"
	"net"
	"net/http"

	grpcprom "github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/utrack/clay/v3/transport"
	"google.golang.org/grpc"
)

type GRPCServer struct {
	grpcServer    *grpc.Server
	gatewayServer *http.Server
	port          string
}

func NewGRPCServer(port string) *GRPCServer {
	m := grpcprom.NewServerMetrics(
		grpcprom.WithServerHandlingTimeHistogram(),
	)
	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(m.UnaryServerInterceptor()),
		grpc.ChainStreamInterceptor(m.StreamServerInterceptor()),
	)
	// register metrics
	prometheus.MustRegister(m)
	m.InitializeMetrics(srv)

	return &GRPCServer{
		port:       port,
		grpcServer: srv,
	}
}

func (s *GRPCServer) Register(svc transport.ServiceDesc) {
	svc.RegisterGRPC(s.grpcServer)
}

func (s *GRPCServer) Start(ctx context.Context) error {
	lc := net.ListenConfig{}
	ln, err := lc.Listen(ctx, "tcp", net.JoinHostPort("", s.port))
	if err != nil {
		return fmt.Errorf("listen addr: %w", err)
	}
	if err := s.grpcServer.Serve(ln); err != nil {
		return fmt.Errorf("serve gRPC server: %w", err)
	}
	return nil
}

func (s *GRPCServer) Shutdown(ctx context.Context) error {
	s.grpcServer.GracefulStop()
	return nil
}
