package cfg

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

const (
	PennylaneAPIURLDefault = "https://app.pennylane.com/api/external/v2"
)

type PennyvatConfig struct {
	Pennylane struct {
		APIURL string `mapstructure:"api_url"`
		APIKey string `mapstructure:"api_key"`
	} `mapstructure:"pennylane"`

	LogLevel string `mapstructure:"log_level"`
}

func Load(configPath string) (*PennyvatConfig, error) {
	v := viper.New()

	// Config file
	v.SetConfigName("config")
	v.SetConfigType("yaml")

	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("./config")
	}

	// Defaults
	v.SetDefault("level", "debug")
	v.SetDefault("pennylane.api_url", PennylaneAPIURLDefault)

	// Environment variables
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	_ = v.BindEnv("pennylane.api_key", "PENNYLANE_API_KEY")

	// Read config file (optional)
	if err := v.ReadInConfig(); err != nil {
		_, notFound := err.(viper.ConfigFileNotFoundError)
		if !notFound {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	var cfg PennyvatConfig
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unable to decode config: %w", err)
	}

	return &cfg, nil
}
