package main

import (
	"context"
	"log"

	"github.com/paintmeyellow/terra/commands"
	"github.com/paintmeyellow/terra/usecases"
)

func main() {
	// create and start CLI
	cmds := commands.Commands{
		CreateServiceUcase: usecases.NewCreateServiceUcase(
			usecases.NewGitInitUcase(),
			usecases.NewGetMetricsUcase(),
		),
	}
	if err := cmds.Run(context.Background()); err != nil {
		log.Fatalln(err)
	}
}
