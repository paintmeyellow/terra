package genhandler

import "text/template"

var genTemplate = template.Must(template.New("gen/main.go").Funcs(funcMap).Option().Parse(`
package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	"github.com/mitchellh/mapstructure"
	"github.com/paintmeyellow/examples"
	"github.com/spf13/cobra"

	{{ $repo := $.Repo }}
	{{ $importConfig := printf "\"%s/internal/config\"" $repo }}
	{{- $importConfig -}}
)

func main() {
	cmds := commands{}
	if err := cmds.Run(context.Background()); err != nil {
		log.Fatalln(err)
	}
}

type commands struct {
}

func (cmds *commands) Run(ctx context.Context) error {
	rootCmd := &cobra.Command{
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}
	genConfigCmd, err := cmds.generateConfigJson(ctx)
	if err != nil {
		return err
	}
	rootCmd.AddCommand(genConfigCmd)
	return rootCmd.ExecuteContext(ctx)
}

func (cmds *commands) generateConfigJson(ctx context.Context) (*cobra.Command, error) {
	cmd := cobra.Command{
		Use:   "config",
		Short: "Generate JSON config file",
		RunE: func(cmd *cobra.Command, args []string) error {
			conf := config.Config{}
			if err := examples.Set(&conf); err != nil {
				return err
			}
			var jsonMap map[string]interface{}
			if err := mapstructure.Decode(conf, &jsonMap); err != nil {
				return err
			}
			jsonData, err := json.MarshalIndent(jsonMap, "", "  ")
			if err != nil {
				return err
			}
			file := ResponseFile{
				Name:    filepath.Join("resources", "config.json"),
				Content: string(jsonData),
			}
			if err := emitFile(&file); err != nil {
				return err
			}
			return nil
		},
	}
	return &cmd, nil
}

type ResponseFile struct {
	Name    string
	Content string
}

func emitFile(file *ResponseFile) error {
	dir := filepath.Dir(file.Name)
	if err := ensureDir(dir); err != nil {
		return err
	}
	f, err := os.Create(file.Name)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(file.Content)
	return err
}

func ensureDir(dir string) error {
	err := os.MkdirAll(dir, os.ModePerm)
	if err != nil && !os.IsExist(err) {
		return err
	}
	return nil
}
`))
