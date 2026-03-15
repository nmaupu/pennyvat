package cfg

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

const (
	PennylaneAPIURLDefault      = "https://app.pennylane.com/api/external/v2"
	PrefixDeductibleABSDefault  = "44566"
	PrefixDeductibleImmoDefault = "44562"
	PrefixCollectedDefault      = "4457"
)

type PennyvatConfig struct {
	Pennylane struct {
		APIURL string `mapstructure:"api_url"`
		APIKey string `mapstructure:"api_key"`
	} `mapstructure:"pennylane"`
	VATAccountsNumberPrefix struct {
		DeductibleABS  string `mapstructure:"deductible_abs"`
		DeductibleImmo string `mapstructure:"deductible_immo"`
		Collected      string `mapstructure:"collected"`
	} `mapstructure:"vat_accounts_number_prefix"`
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
	v.SetDefault("pennylane.api_url", PennylaneAPIURLDefault)
	v.SetDefault("vat_accounts_number_prefix.deductible_abs", PrefixDeductibleABSDefault)
	v.SetDefault("vat_accounts_number_prefix.deductible_immo", PrefixDeductibleImmoDefault)
	v.SetDefault("vat_accounts_number_prefix.collected", PrefixCollectedDefault)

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
