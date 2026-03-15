package main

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
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})
	log.Info().Msg("Loading config")
	cfg, err := cfg.Load("./config.yaml")
	if err != nil {
		panic(err)
	}

	log.Debug().Interface("config", cfg).Send()

	// clients
	client := api.NewClient(cfg, &log.Logger)
	accountsClient := client.NewLedgerAccountsClient()
	entryLinesClient := client.NewLedgerEntryLinesClient()
	entryClient := client.NewLedgerEntryClient()
	ctx := context.Background()

	accounts := []model.LedgerAccount{}
	for _, prefix := range []string{
		cfg.VATAccountsNumberPrefix.Collected,
		cfg.VATAccountsNumberPrefix.DeductibleABS,
		cfg.VATAccountsNumberPrefix.DeductibleImmo,
		"70",
	} {
		results, e := accountsClient.ListLedgerAccountsByPrefix(ctx, prefix)
		if e != nil {
			log.Error().Err(err).Msg("An error occurred listing accounts")
			os.Exit(1)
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

	items, err := entryLinesClient.ListLedgerEntryLines(ctx, 2026, 2, accounts)
	if err != nil {
		log.Error().Err(err).Msg("An error occurred listing ledger entry lines")
		os.Exit(1)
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
			log.Error().Err(err).Str("credit", item.Debit).Msg("Unable to convert amount to float64")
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

	// b, _ := json.Marshal(items)
	// fmt.Println(string(b))
}
