package cli

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/nmaupu/pennyvat/api"
	"github.com/nmaupu/pennyvat/cfg"
	"github.com/nmaupu/pennyvat/model"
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

	client := api.NewClient(config, &log.Logger)
	if client == nil {
		return fmt.Errorf("failed to create API client")
	}

	accountsClient := client.NewLedgerAccountsClient()
	entryLinesClient := client.NewLedgerEntryLinesClient()
	entryClient := client.NewLedgerEntryClient()
	ctx := context.Background()

	accounts := []model.LedgerAccount{}
	for _, prefix := range []string{
		config.VATAccountsNumberPrefix.Collected,
		config.VATAccountsNumberPrefix.DeductibleABS,
		config.VATAccountsNumberPrefix.DeductibleImmo,
		"70",
	} {
		results, err := accountsClient.ListLedgerAccountsByPrefix(ctx, prefix)
		if err != nil {
			return fmt.Errorf("listing accounts by prefix %q: %w", prefix, err)
		}
		log.Debug().
			Int("number", len(results)).
			Str("prefix", prefix).
			Msg("Got account info")
		accounts = append(accounts, results...)
	}

	for _, acc := range accounts {
		log.Debug().
			Str("number", acc.Number).
			Int64("id", acc.ID).
			Str("name", acc.Label).
			Msg("Account")
	}

	items, err := entryLinesClient.ListLedgerEntryLines(ctx, year, month, accounts)
	if err != nil {
		return fmt.Errorf("listing ledger entry lines: %w", err)
	}

	lines := []string{}
	for _, item := range items {
		entry, err := entryClient.Get(ctx, item.LedgerEntry.ID)
		if err != nil {
			log.Error().Err(err).Int64("id", item.ID).Msg("An error occurred getting ledger entry")
			continue
		}
		credit, err := strconv.ParseFloat(item.Credit, 64)
		if err != nil {
			log.Error().Err(err).Str("credit", item.Credit).Msg("Unable to convert amount to float64")
			continue
		}
		debit, err := strconv.ParseFloat(item.Debit, 64)
		if err != nil {
			log.Error().Err(err).Str("debit", item.Debit).Msg("Unable to convert amount to float64")
			continue
		}
		amount := debit
		if amount == 0.0 {
			amount = -1 * credit
		}
		lines = append(lines, fmt.Sprintf("%0.2f (%s) - %s", amount, item.LedgerAccount.Number, entry.Label))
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

