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

	{{ range $svc := .ProtoServices }}
		{{ $baseName := $svc.Name | lowerCamel }}
		{{ $baseName }}SvcImpl := {{ $baseName }}Impl.New{{ $baseName | camel }}()
		{{ $baseName }}SvcPb := {{ $baseName }}Pb.New{{ $baseName | camel }}ServiceDesc({{ $baseName }}SvcImpl)
		{{ $baseName }}SvcPb.RegisterGRPC(grpcServer)
	{{ end }}

	// register metrics
	prometheus.MustRegister(srvMetrics)
	srvMetrics.InitializeMetrics(grpcServer)

	// create debug server
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	{{- if gt (len .ProtoServices) 1 }}
		{{- range $svc := .ProtoServices -}}
		{{ $path := printf "/swagger/%s" ($svc.Name | kebab) }}
			mux.Handle("{{ $path }}/", http.StripPrefix("{{ $path }}",
				swaggerui.Handler({{ $svc.Name | lowerCamel }}SvcPb.SwaggerDef())),
			)
		{{- end }}
	{{- else }}
		mux.Handle("/swagger/", http.StripPrefix("/swagger", swaggerui.Handler(demoServiceSvcPb.SwaggerDef())))
	{{- end }}

	debugServer := http.Server{
		Addr:              net.JoinHostPort("", conf.DebugServer.Port),
		ReadHeaderTimeout: time.Second,
		Handler:           mux,
	}

	errg, ctx := errgroup.WithContext(context.Background())

	// start gRPC server
	errg.Go(func() error {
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
`))
