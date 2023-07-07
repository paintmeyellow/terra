package genhandler

import "text/template"

var mainTemplate = template.Must(template.New("main.go").Funcs(funcMap).Option().Parse(`
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/pprof"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcprom "github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"

	{{ $repo := $.Repo }}
	{{ $importConfig := printf "\"%s/internal/config\"" $repo }}
	{{- $importConfig -}}
	{{ range $proto := .ProtoFiles }}
		{{ $proto | fileName | lowerCamel }}Pb "{{ $repo }}/pkg/{{ $proto | fileName | kebab }}"
		{{ $proto | fileName | lowerCamel }}Impl "{{ $repo }}/internal/app/{{ $proto | fileName | kebab }}"
	{{ end }}
)

var srvMetrics = grpcprom.NewServerMetrics(
	grpcprom.WithServerHandlingTimeHistogram(),
)

func main() {
	l := newLogger()
	defer func() { _ = l.Sync() }()
	zap.ReplaceGlobals(l)
	log := l.Sugar()

	conf, err := config.Load("resources", "config", "json")
	if err != nil {
		log.Fatalf("unable to load config: %s", err)
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(srvMetrics.UnaryServerInterceptor()),
		grpc.ChainStreamInterceptor(srvMetrics.StreamServerInterceptor()),
	)

	{{ range $proto := .ProtoFiles }}
		{{ $baseName := $proto | fileName | lowerCamel }}
		{{ $baseName }}SvcImpl := {{ $baseName }}Impl.New{{ $baseName | camel }}()
		{{ $baseName }}SvcPb := {{ $baseName }}Pb.New{{ $baseName | camel }}ServiceDesc({{ $baseName }}SvcImpl)
		{{ $baseName }}SvcPb.RegisterGRPC(grpcServer)
	{{ end }}

	// register metrics
	prometheus.MustRegister(srvMetrics)
	srvMetrics.InitializeMetrics(grpcServer)

	// create HTTP server
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)

	httpServer := http.Server{
		Addr:              net.JoinHostPort("", conf.HTTPServer.Port),
		ReadHeaderTimeout: time.Second,
		Handler:           mux,
	}

	g, ctx := errgroup.WithContext(context.Background())

	// start gRPC server
	g.Go(func() error {
		log.Info("starting grpc server...")
		ln, err := net.Listen("tcp", net.JoinHostPort("", conf.GRPCServer.Port))
		if err != nil {
			return fmt.Errorf("failed to listen: %w", err)
		}
		if err := grpcServer.Serve(ln); err != nil {
			return fmt.Errorf("failed to serve gRPC server: %w", err)
		}
		return nil
	})

	// start HTTP server
	g.Go(func() error {
		log.Info("starting http server...")
		err := httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("failed to serve HTTP server: %w", err)
		}
		return nil
	})

	// graceful shutdown
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		log.Info("got signal %s, attempting graceful shutdown", s)
	case <-ctx.Done():
		log.Fatal("context cancelled")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	log.Info("shutting down gRPC server...")
	grpcServer.GracefulStop()

	log.Info("shutting down HTTP server...")
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("failed to gracefully shutdown HTTP server: %s", err)
	}

	if err := g.Wait(); err != nil {
		log.Fatal(err)
	}
	log.Info("servers gracefully stopped.")
}

func newLogger() *zap.Logger {
	c := zap.NewProductionConfig()
	c.Sampling = &zap.SamplingConfig{
		Initial:    100,
		Thereafter: 100,
	}
	c.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	l, _ := c.Build(
		zap.AddStacktrace(zap.ErrorLevel),
	)
	return l
}
`))
