package genhandler

import "text/template"

var appTemplate = template.Must(template.New("app.go").Funcs(funcMap).Option().Parse(`
// Package app
package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/paintmeyellow/terra/pkg/server"
	"golang.org/x/sync/errgroup"
)

type App struct {
	grpcSrv  *server.GRPCServer
	gwSrv    *server.GatewayServer
	debugSrv *server.DebugServer
}

func New(grpcSrv *server.GRPCServer, gwSrv *server.GatewayServer, debugSrv *server.DebugServer) *App {
	return &App{
		grpcSrv:  grpcSrv,
		gwSrv:    gwSrv,
		debugSrv: debugSrv,
	}
}

func (app *App) Start(ctx context.Context) error {
	errg, ctx := errgroup.WithContext(ctx)

	errg.Go(func() error {
		log.Println("starting grpc server...")
		if err := app.grpcSrv.Start(ctx); err != nil {
			return fmt.Errorf("start grpc server: %w", err)
		}
		return nil
	})

	errg.Go(func() error {
		log.Println("starting gateway server...")
		err := app.gwSrv.Start(ctx)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("start gateway server: %w", err)
		}
		return nil
	})

	errg.Go(func() error {
		log.Println("starting debug server...")
		err := app.debugSrv.Start(ctx)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("start debug server: %w", err)
		}
		return nil
	})

	// graceful shutdown
	errg.Go(func() error {
		interrupt := make(chan os.Signal, 1)
		signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

		select {
		case s := <-interrupt:
			log.Printf("got signal %s, attempting graceful shutdown\n", s)
		case <-ctx.Done():
			log.Println("context canceled by error group")
		}
		return app.Stop()
	})

	if err := errg.Wait(); err != nil {
		return fmt.Errorf("app terminated with error: %w", err)
	}
	return nil
}

func (app *App) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	log.Println("shutting down gRPC server...")
	if err := app.grpcSrv.Shutdown(ctx); err != nil {
		return fmt.Errorf("gracefully shutdown grpc server: %w", err)
	}
	log.Println("shutting down gateway server...")
	if err := app.gwSrv.Shutdown(ctx); err != nil {
		return fmt.Errorf("gracefully shutdown gateway server: %w", err)
	}
	log.Println("shutting down debug server...")
	if err := app.debugSrv.Shutdown(ctx); err != nil {
		return fmt.Errorf("gracefully shutdown debug server: %w", err)
	}
	log.Println("servers gracefully stopped.")
	return nil
}
`))
