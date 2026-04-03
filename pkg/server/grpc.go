package server

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"
)

type ServiceDesc interface {
	RegisterGRPC(srv *grpc.Server)
}

type GRPCServer struct {
	grpcServer *grpc.Server
	port       string
}

func NewGRPCServer(port string, opts ...grpc.ServerOption) *GRPCServer {
	srv := grpc.NewServer(opts...)

	return &GRPCServer{
		port:       port,
		grpcServer: srv,
	}
}

func (s *GRPCServer) Register(svc ServiceDesc) {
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
