package genhandler

import "text/template"

var mainTemplate = template.Must(template.New("main.go").Funcs(funcMap).Option().Parse(`
// Package main is the entry point for the Go program. It contains the main function
// that is automatically executed when the program is run. This package serves as the
// starting point and control center of the entire application.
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

	"github.com/flowchartsman/swaggerui"
	grpcprom "github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"

	{{ $repo := $.Repo }}
	{{ $importConfig := printf "\"%s/internal/config\"" $repo }}
	{{- $importConfig -}}
	{{- range $svc := .ProtoServices }}
		{{ $svc.Name | lowerCamel }}Pb "{{ $repo }}/pkg/{{ $svc.Name | kebab }}"
		{{ $svc.Name | lowerCamel }}Impl "{{ $repo }}/internal/app/{{ $svc.Name | kebab }}"
	{{- end }}
)

//revive:disable-next-line:cognitive-complexity,cyclomatic
func main() {
	conf, err := config.Load("resources", "config", "json")
	if err != nil {
		panic(fmt.Sprintf("unable to load config: %s", err))
	}

	l := newLogger()
	defer func() { _ = l.Sync() }()
	zap.ReplaceGlobals(l)
	log := l.Sugar()

	srvMetrics := grpcprom.NewServerMetrics(
		grpcprom.WithServerHandlingTimeHistogram(),
	)
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(srvMetrics.UnaryServerInterceptor()),
		grpc.ChainStreamInterceptor(srvMetrics.StreamServerInterceptor()),
	)

	gwMux := runtime.NewServeMux()
	mux := http.NewServeMux()
	mux.Handle("/", gwMux)

	{{ range $svc := .ProtoServices }}
		{{ $baseName := $svc.Name | lowerCamel }}
		{{ $baseName }}SvcImpl := {{ $baseName }}Impl.New{{ $baseName | camel }}()
		{{ $baseName }}SvcDesc := {{ $baseName }}SvcImpl.GetDescription()
		{{ $baseName }}SvcDesc.RegisterGRPC(grpcServer)

		err = {{ $baseName }}Pb.Register{{ $svc.Name | camel }}HandlerServer(context.Background(), gwMux, {{ $baseName }}SvcImpl)
		if err != nil {
			log.Fatal(err)
		}
		mux.Handle("/swagger/{{ $svc.Name | kebab }}/", http.StripPrefix("/swagger/{{ $svc.Name | kebab }}",
			swaggerui.Handler({{ $baseName }}SvcDesc.SwaggerDef())),
		)
	{{ end }}

	gatewayServer := http.Server{
		Addr:              net.JoinHostPort("", conf.GatewayServer.Port),
		ReadHeaderTimeout: time.Second,
		Handler:           withCORS(mux),
	}

	// register metrics
	prometheus.MustRegister(srvMetrics)
	srvMetrics.InitializeMetrics(grpcServer)

	// create debug server
	mux = http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)

	debugServer := http.Server{
		Addr:              net.JoinHostPort("", conf.DebugServer.Port),
		ReadHeaderTimeout: time.Second,
		Handler:           mux,
	}

	errg, ctx := errgroup.WithContext(context.Background())

	// start gRPC server
	errg.Go(func() error {
		log.Info("starting grpc server...")
		lc := net.ListenConfig{}
		ln, err := lc.Listen(ctx, "tcp", net.JoinHostPort("", conf.GRPCServer.Port))
		if err != nil {
			return fmt.Errorf("failed to listen: %w", err)
		}
		if err := grpcServer.Serve(ln); err != nil {
			return fmt.Errorf("failed to serve gRPC server: %w", err)
		}
		return nil
	})

	// start gateway server
	errg.Go(func() error {
		log.Info("starting gateway server...")
		err := gatewayServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("failed to serve gateway server: %w", err)
		}
		return nil
	})

	// start Debug server
	errg.Go(func() error {
		log.Info("starting debug server...")
		err := debugServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("failed to serve debug server: %w", err)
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
		log.Info("context canceled")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	log.Info("shutting down gRPC server...")
	grpcServer.GracefulStop()

	log.Info("shutting down gateway server...")
	if err := gatewayServer.Shutdown(shutdownCtx); err != nil {
		log.Errorf("failed to gracefully shutdown gateway server: %s", err)
		return
	}

	log.Info("shutting down debug server...")
	if err := debugServer.Shutdown(shutdownCtx); err != nil {
		log.Errorf("failed to gracefully shutdown debug server: %s", err)
		return
	}

	if err := errg.Wait(); err != nil {
		log.Error(err)
		return
	}
	log.Info("servers gracefully stopped.")
}

func newLogger() *zap.Logger {
	c := zap.NewProductionConfig()
	c.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	l, _ := c.Build(
		zap.AddStacktrace(zap.ErrorLevel),
	)
	return l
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
`))
