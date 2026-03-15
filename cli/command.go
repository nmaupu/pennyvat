package cli

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/nmaupu/pennyvat/api"
	"github.com/nmaupu/pennyvat/cfg"
	"github.com/nmaupu/pennyvat/vat"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	configPath string
	logLevel   string
)

// RootCmd is the root command.
var RootCmd = &cobra.Command{
	Use:   "pennyvat",
	Short: "Pennyvat - VAT processing with Pennylane",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if configPath != "" {
			viper.SetConfigFile(configPath)
			if err := viper.ReadInConfig(); err == nil {
				logLevel = viper.GetString("level")
				if logLevel == "" {
					logLevel = "debug"
				}
			}
		}
		if err := setupLogLevel(logLevel); err != nil {
			return err
		}
		return nil
	},
}

// VatCmd is the vat subcommand.
var VatCmd = &cobra.Command{
	Use:   "vat",
	Short: "Process VAT for a given period",
	RunE:  runVat,
}

func init() {
	RootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "config file to load")
	RootCmd.PersistentFlags().StringVar(&logLevel, "level", "debug", "log level (trace, debug, info, warn, error)")

	_ = viper.BindPFlag("config", RootCmd.PersistentFlags().Lookup("config"))
	_ = viper.BindPFlag("level", RootCmd.PersistentFlags().Lookup("level"))

	RootCmd.AddCommand(VatCmd)

	prevYear, prevMonth := previousMonth()
	VatCmd.Flags().Int("year", prevYear, "year to process")
	VatCmd.Flags().Int("month", prevMonth, "month to process")
}

func setupLogLevel(level string) error {
	l, err := zerolog.ParseLevel(level)
	if err != nil {
		return err
	}
	zerolog.SetGlobalLevel(l)
	return nil
}

func previousMonth() (year, month int) {
	now := time.Now()
	t := now.AddDate(0, -1, 0)
	return t.Year(), int(t.Month())
}

func runVat(cmd *cobra.Command, args []string) error {
	year, _ := cmd.Flags().GetInt("year")
	month, _ := cmd.Flags().GetInt("month")

	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})
	log.Info().Msg("Loading config")
	config, err := cfg.Load(configPath)
	if err != nil {
		return err
	}

	log.Debug().Interface("config", config).Send()

	clients := api.NewClients(config, &log.Logger)

	svc := &vat.Service{
		Accounts:   clients.GetLedgerAccountsClient(),
		EntryLines: clients.GetLedgerEntryLinesClient(),
		Entries:    clients.GetLedgerEntryClient(),
		Logger:     &log.Logger,
	}

	ctx := context.Background()
	lines, err := svc.ComputeVAT(ctx, year, month, config.VATAccountNumberPrefixes)
	if err != nil {
		return err
	}

	for _, line := range lines {
		fmt.Println(line)
	}

	return nil
}

// Execute runs the root command. It is called from main.
func Execute() error {
	return RootCmd.Execute()
}
