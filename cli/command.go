package cli

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/nmaupu/pennyvat/api"
	"github.com/nmaupu/pennyvat/cfg"
	"github.com/nmaupu/pennyvat/model"
	"github.com/nmaupu/pennyvat/vat"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var (
	configPath string
	logLevel   string
	appConfig  *cfg.PennyvatConfig
)

// RootCmd is the root command.
var RootCmd = &cobra.Command{
	Use:   "pennyvat",
	Short: "Pennyvat - VAT processing with Pennylane",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

		config, err := cfg.Load(configPath)
		if err != nil {
			return err
		}
		appConfig = config

		level := config.LogLevel
		if cmd.Flags().Changed("log_level") {
			level = logLevel
		}
		return setupLogLevel(level)
	},
}

// VatCmd is the vat subcommand.
var VatCmd = &cobra.Command{
	Use:          "vat",
	Short:        "Process VAT for a given period",
	RunE:         runVat,
	SilenceUsage: true,
}

func init() {
	RootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "config file to load")
	RootCmd.PersistentFlags().StringVar(&logLevel, "log_level", "debug", "log level (trace, debug, info, warn, error)")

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

	log.Trace().Interface("config", appConfig).Send()

	clients := api.NewClients(appConfig, &log.Logger)
	svc := vat.Newservice(clients, &log.Logger)

	ctx := context.Background()
	lines, err := svc.ComputeVAT(ctx, year, month, model.GetAllPrefixes())
	if err != nil {
		return err
	}

	for _, line := range lines {
		fmt.Println(line)
	}

	ca3, err := svc.ComputeCA3(lines)
	if err != nil {
		return err
	}

	fmt.Println("")
	fmt.Println("----------")
	fmt.Println("Beware: invoices are taken into account during the month it has been issued (Google...)!")
	fmt.Println("----------")
	fmt.Println(ca3)

	return nil
}

// Execute runs the root command. It is called from main.
func Execute() error {
	return RootCmd.Execute()
}
