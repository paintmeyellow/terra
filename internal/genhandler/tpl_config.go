package genhandler

import "text/template"

var configTemplate = template.Must(template.New("config.go").Funcs(funcMap).Option().Parse(`
// Package config provides configuration management for Go programs.
// It enables loading, parsing, and accessing configuration values from multiple sources.
// This package promotes modular and flexible configuration handling.
package config

import (
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

// Config represents the configuration settings for the program.
type Config struct {
	GRPCServer GRPCServer ` + "`mapstructure:\"grpc_server\" validate:\"required\"`" + `
	GatewayServer GatewayServer ` + "`mapstructure:\"gateway_server\" validate:\"required\"`" + `
	DebugServer DebugServer ` + "`mapstructure:\"debug_server\" validate:\"required\"`" + `
}

// DebugServer holds the configuration for the debug server.
type DebugServer struct {
	// Port specifies the port on which the server should listen.
	Port string ` + "`mapstructure:\"port\" validate:\"required\"`" + `
}

// GRPCServer holds the configuration for the GRPC server.
type GRPCServer struct {
	// Port specifies the port on which the server should listen.
	Port string ` + "`mapstructure:\"port\" validate:\"required\"`" + `
}

// GatewayServer holds the configuration for the gateway server.
type GatewayServer struct {
	// Port specifies the port on which the server should listen.
	Port string ` + "`mapstructure:\"port\" validate:\"required\"`" + `
}

// Load loads the configuration from the specified file path, name, and type.
func Load(configPath, configName, configType string) (*Config, error) {
	v := viper.New()
	v.AddConfigPath(configPath)
	v.SetConfigName(configName)
	v.SetConfigType(configType)

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read in config failed: %w", err)
	}

	var conf Config
	if err := v.Unmarshal(&conf); err != nil {
		return nil, fmt.Errorf("unmarshal config failed: %w", err)
	}

	validate := validator.New()
	if err := validate.Struct(&conf); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &conf, nil
}
`))

var configJSONTemplate = template.Must(template.New("config.json").Funcs(funcMap).Option().Parse(`
{
  "grpc_server": {
    "port": "7000"
  },
  "gateway_server": {
    "port": "7001"
  },
  "debug_server": {
    "port": "7002"
  }
}
`))
