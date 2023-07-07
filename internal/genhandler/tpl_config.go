package genhandler

import "text/template"

var configTemplate = template.Must(template.New("config.go").Funcs(funcMap).Option().Parse(`
package config

import (
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

type Config struct {
	GRPCServer GRPCServer ` + "`mapstructure:\"grpc_server\" validate:\"required\"`" + `
	DebugServer DebugServer ` + "`mapstructure:\"debug_server\" validate:\"required\"`" + `
}

type DebugServer struct {
	Port string ` + "`mapstructure:\"port\" validate:\"required\"`" + `
}

type GRPCServer struct {
	Port string ` + "`mapstructure:\"port\" validate:\"required\"`" + `
}

// Load загружает конфигурацию.
func Load(configPath string, configName string, configType string) (*Config, error) {
	v := viper.New()
	v.AddConfigPath(configPath)
	v.SetConfigName(configName)
	v.SetConfigType(configType)

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	var conf Config
	if err := v.Unmarshal(&conf); err != nil {
		return nil, err
	}

	validate := validator.New()
	if err := validate.Struct(&conf); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &conf, nil
}
`))

var configJsonTemplate = template.Must(template.New("config.json").Funcs(funcMap).Option().Parse(`
{
  "grpc_server": {
    "port": "8080"
  },
  "debug_server": {
    "port": "9090"
  }
}
`))
