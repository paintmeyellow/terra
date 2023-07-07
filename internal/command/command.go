package command

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/paintmeyellow/terra/internal/genhandler"
)

const (
	namespace = "repo.developzilla.com/adsterratech"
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

	genConfCmd, err := cmds.genConfig(ctx)
	if err != nil {
		return err
	}
	gen := cobra.Command{Use: "generate"}
	gen.AddCommand(genConfCmd)
	rootCmd.AddCommand(&gen)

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
			opts := []genhandler.Option{
				genhandler.ServiceName(args[0]),
				genhandler.ProtoFiles(protoFiles),
				genhandler.Namespace(namespace),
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

func (cmds *Commands) genConfig(ctx context.Context) (*cobra.Command, error) {
	var force bool
	cmd := cobra.Command{
		Use:     "config",
		Short:   "Generate JSON config",
		Example: "terra generate config",
		RunE: func(cmd *cobra.Command, args []string) error {
			exists, err := fileExists(filepath.Join("resources", "config.json"))
			if err != nil {
				return err
			}
			if exists && !force {
				cmd.Printf(color.YellowString("Config file already exists, to owerride it use --force"))
				return nil
			}
			g := genhandler.New()
			if err := g.GenerateConfig(); err != nil {
				return fmt.Errorf(color.RedString(err.Error()))
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Override config file")
	return &cmd, nil
}

func fileExists(filename string) (bool, error) {
	_, err := os.Stat(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
