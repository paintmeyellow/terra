// Package command
package command

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/paintmeyellow/terra/internal/descriptor"
	"github.com/paintmeyellow/terra/internal/generator"
	"github.com/paintmeyellow/terra/internal/vendorer"
)

const (
	namespace = "github.com/paintmeyellow"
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
	var (
		protoFiles   []string
		withPostgres bool
	)
	cmd := cobra.Command{
		Use:     "init",
		Short:   "Initialize service",
		Example: "terra init demoservice --proto api/demo-service.proto",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errors.New("service name must be provided")
			}
			serviceName := args[0]
			if err := vendorer.VendorAll(); err != nil {
				return err
			}
			reg := descriptor.NewRegistry(protoFiles)
			if err := reg.GenerateDescriptors(); err != nil {
				return err
			}
			defer reg.CleanDescriptors()
			if err := reg.Populate(); err != nil {
				return err
			}
			opts := []generator.Option{
				generator.ServiceName(serviceName),
				generator.ProtoFiles(protoFiles),
				generator.ProtoServices(reg.Services()),
				generator.Namespace(namespace),
				generator.WithPostgres(withPostgres),
			}
			g := generator.New(opts...)
			if err := g.Generate(); err != nil {
				return errors.New(color.RedString(err.Error()))
			}
			bootstrap := exec.Command("sh", "scripts/init.sh")
			bootstrap.Stdout = os.Stdout
			bootstrap.Stderr = os.Stderr
			if err := bootstrap.Run(); err != nil {
				return fmt.Errorf("run bootstrap script: %w", err)
			}

			return nil
		},
	}
	cmd.Flags().StringArrayVar(&protoFiles, "proto", []string{}, "Path to .proto scheme")
	cmd.Flags().BoolVar(&withPostgres, "with-postgres", false, "Generate database infrastructure (pgxpool + repository)")

	if err := cmd.MarkFlagRequired("proto"); err != nil {
		return nil, err
	}
	return &cmd, nil
}
