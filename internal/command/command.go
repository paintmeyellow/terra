// Package command
package command

import (
	"context"

	"github.com/spf13/cobra"
)

const (
	namespace = "github.com/paintmeyellow"
	apiDir    = "api"
)

type Commands struct{}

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

func (cmds *Commands) initService(context.Context) (*cobra.Command, error) {
	cmd := cobra.Command{
		Use:     "init",
		Short:   "Initialize service from proto files",
		Example: "terra init",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := newServiceInitCtx()
			return ctx.Run()
		},
	}
	return &cmd, nil
}
