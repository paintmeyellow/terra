// Package server
package server

import (
	"context"
	"net"
	"net/http"
	"net/http/pprof"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type DebugServer struct {
	httpServer *http.Server
}

func NewDebugServer(port string) *DebugServer {
	return &DebugServer{
		httpServer: &http.Server{
			Addr:              net.JoinHostPort("", port),
			ReadHeaderTimeout: time.Second,
		},
	}
}

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	return mux
}

func (s *DebugServer) Start(ctx context.Context) error {
	s.httpServer.Handler = routes()
	return s.httpServer.ListenAndServe()
}

func (s *DebugServer) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
