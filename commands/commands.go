package commands

import (
	"context"
	"errors"

	"github.com/spf13/cobra"

	"github.com/paintmeyellow/terra/usecases"
)

type Commands struct {
	CreateServiceUcase *usecases.CreateServiceUcase
}

func (cmds *Commands) Run(ctx context.Context) error {
	rootCmd := &cobra.Command{
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}
	createServiceCmd, err := cmds.createService(ctx)
	if err != nil {
		return err
	}
	rootCmd.AddCommand(createServiceCmd)
	return rootCmd.ExecuteContext(ctx)
}

func (cmds *Commands) createService(ctx context.Context) (*cobra.Command, error) {
	var (
		protofiles []string
	)
	cmd := cobra.Command{
		Use:     "init",
		Short:   "Initialize service",
		Example: "terra init demoservice --proto pb/demoservice/demo-service.proto",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errors.New("service name must be provided.")
			}
			dto := usecases.CreateServiceDTO{
				ServiceName: args[0],
				Protofiles:  protofiles,
			}
			if err := cmds.CreateServiceUcase.Handle(ctx, &dto); err != nil {
				return err
			}
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&protofiles, "proto", []string{}, "Path to .proto scheme")
	if err := cmd.MarkFlagRequired("proto"); err != nil {
		return nil, err
	}
	return &cmd, nil
}
