package genhandler

import "text/template"

var mainTemplate = template.Must(template.New("main.go").Funcs(funcMap).Option().Parse(`
// Package main is the entry point for the Go program. It contains the main function
// that is automatically executed when the program is run. This package serves as the
// starting point and control center of the entire application.
package main

import (
	"context"
	"fmt"
	"log"

	{{ $repo := $.Repo }}
	"{{ $repo }}/internal/config"
	"{{ $repo }}/internal/app"
	"github.com/paintmeyellow/terra/pkg/server"
)

func main() {
	conf, err := config.Load("resources", "config", "json")
	if err != nil {
		panic(fmt.Sprintf("unable to load config: %s", err))
	}

	ctx := context.Background()

	application := app.New(
		server.NewGRPCServer(conf.GRPCServer.Port),
		server.NewGatewayServer(conf.GatewayServer.Port, conf.GRPCServer.Port),
		server.NewDebugServer(conf.DebugServer.Port),
	)

	application.RegisterServices()

	if err := application.Start(ctx); err != nil {
		log.Fatalf("start application %s", err)
	}
}
`))
