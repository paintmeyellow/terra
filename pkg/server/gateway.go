package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/flowchartsman/swaggerui"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GatewayServer struct {
	grpcAddr    string
	httpServer  *http.Server
	handlers    []HTTPRegistrar
	swaggerDefs map[string][]byte
}

type HTTPRegistrar func(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error

func NewGatewayServer(port string, grpcPort string) *GatewayServer {
	return &GatewayServer{
		grpcAddr: net.JoinHostPort("", grpcPort),
		httpServer: &http.Server{
			Addr:              net.JoinHostPort("", port),
			ReadHeaderTimeout: time.Second,
		},
		swaggerDefs: make(map[string][]byte),
	}
}

func (s *GatewayServer) RegisterSwagger(name string, content []byte) {
	s.swaggerDefs[name] = content
}

func (s *GatewayServer) RegisterHandler(h HTTPRegistrar) {
	s.handlers = append(s.handlers, h)
}

func (s *GatewayServer) setupHandler(ctx context.Context) (http.Handler, error) {
	gwMux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	for _, h := range s.handlers {
		if err := h(ctx, gwMux, s.grpcAddr, opts); err != nil {
			return nil, fmt.Errorf("register handler from endpoint: %w", err)
		}
	}

	mux := http.NewServeMux()
	mux.Handle("/", gwMux)
	for name, content := range s.swaggerDefs {
		mux.Handle("/swagger/"+name+"/", http.StripPrefix("/swagger/"+name, swaggerui.Handler(content)))
	}

	return withCORS(mux), nil
}

func (s *GatewayServer) Start(ctx context.Context) error {
	h, err := s.setupHandler(ctx)
	if err != nil {
		return fmt.Errorf("setup handler: %w", err)
	}
	s.httpServer.Handler = h

	err = s.httpServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve gateway server: %w", err)
	}
	return nil
}

func (s *GatewayServer) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func withCORS(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, Authorization, X-CSRF-Token")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		h.ServeHTTP(w, r)
	})
}
