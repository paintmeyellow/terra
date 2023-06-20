package commands

import (
	"context"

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
		path string
	)
	cmd := cobra.Command{
		Use:   "create",
		Short: "Create new service",
		Run: func(cmd *cobra.Command, _ []string) {
			err := cmds.CreateServiceUcase.Handle(ctx, path)
			if err != nil {
				cmd.PrintErrln(err)
			}
			cmd.Println("Cmd Done.")
		},
	}
	cmd.Flags().StringVarP(&path, "path", "", "", "Project path")
	if err := cmd.MarkFlagRequired("path"); err != nil {
		return nil, err
	}
	return &cmd, nil
}
