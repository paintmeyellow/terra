package command

import (
	"context"
	"errors"
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/paintmeyellow/terra/internal/descriptor"
	"github.com/paintmeyellow/terra/internal/genhandler"
	"github.com/paintmeyellow/terra/internal/vendorer"
)

const (
	namespace   = "repo.developzilla.com/adsterratech"
	stableCIRef = "2023.07.5"
)

type Commands struct {
}

func (cmds *Commands) Run(ctx context.Context) error {
	rootCmd := &cobra.Command{
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}
	initServiceCmd, err := cmds.initService(ctx)
	if err != nil {
		return err
	}
	rootCmd.AddCommand(initServiceCmd)

	return rootCmd.ExecuteContext(ctx)
}

func (cmds *Commands) initService(ctx context.Context) (*cobra.Command, error) {
	var (
		protoFiles []string
	)
	cmd := cobra.Command{
		Use:     "init",
		Short:   "Initialize service",
		Example: "terra init demoservice --proto api/demo-service.proto",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errors.New("service name must be provided.")
			}
			serviceName := args[0]
			if err := vendorer.VendorAll(); err != nil {
				return err
			}
			reg := descriptor.NewRegistry(protoFiles)
			if err := reg.GenerateDescriptors(); err != nil {
				return err
			}
			defer reg.Sweep()
			if err := reg.Enrich(); err != nil {
				return err
			}
			fmt.Println(reg.Services())
			return nil
			opts := []genhandler.Option{
				genhandler.ServiceName(serviceName),
				genhandler.ProtoFiles(protoFiles),
				genhandler.ProtoServices(reg.Services()),
				genhandler.Namespace(namespace),
				genhandler.CIRef(stableCIRef),
			}
			g := genhandler.New(opts...)
			if err := g.InitializeService(); err != nil {
				return fmt.Errorf(color.RedString(err.Error()))
			}
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&protoFiles, "proto", []string{}, "Path to .proto scheme")
	if err := cmd.MarkFlagRequired("proto"); err != nil {
		return nil, err
	}
	return &cmd, nil
}
