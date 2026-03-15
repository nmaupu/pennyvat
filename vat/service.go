package vat

import (
	"context"
	"fmt"
	"strconv"

	"github.com/nmaupu/pennyvat/api"
	"github.com/nmaupu/pennyvat/model"
	"github.com/rs/zerolog"
)

type Line struct {
	Amount        float64
	AccountNumber string
	Label         string
}

func (l Line) String() string {
	return fmt.Sprintf("%0.2f (%s) - %s", l.Amount, l.AccountNumber, l.Label)
}

type Service struct {
	Accounts   api.LedgerAccountsClient
	EntryLines api.LedgerEntryLinesClient
	Entries    api.LedgerEntryClient
	Logger     *zerolog.Logger
}

func (s *Service) ComputeVAT(ctx context.Context, year, month int, prefixes []string) ([]Line, error) {
	accounts, err := s.fetchAccounts(ctx, prefixes)
	if err != nil {
		return nil, err
	}

	items, err := s.EntryLines.ListLedgerEntryLines(ctx, year, month, accounts)
	if err != nil {
		return nil, fmt.Errorf("listing ledger entry lines: %w", err)
	}

	return s.buildLines(ctx, items)
}

func (s *Service) fetchAccounts(ctx context.Context, prefixes []string) ([]model.LedgerAccount, error) {
	var accounts []model.LedgerAccount
	for _, prefix := range prefixes {
		results, err := s.Accounts.ListLedgerAccountsByPrefix(ctx, prefix)
		if err != nil {
			return nil, fmt.Errorf("listing accounts by prefix %q: %w", prefix, err)
		}
		s.Logger.Debug().
			Int("count", len(results)).
			Str("prefix", prefix).
			Msg("Got accounts for prefix")
		accounts = append(accounts, results...)
	}

	for _, acc := range accounts {
		s.Logger.Debug().
			Str("number", acc.Number).
			Int64("id", acc.ID).
			Str("name", acc.Label).
			Msg("Account")
	}

	return accounts, nil
}

func (s *Service) buildLines(ctx context.Context, items []model.LedgerEntryLine) ([]Line, error) {
	var lines []Line
	for _, item := range items {
		entry, err := s.Entries.Get(ctx, item.LedgerEntry.ID)
		if err != nil {
			s.Logger.Error().Err(err).Int64("id", item.ID).Msg("Failed to get ledger entry")
			continue
		}

		amount, err := computeAmount(item.Debit, item.Credit)
		if err != nil {
			s.Logger.Error().Err(err).Int64("id", item.ID).Msg("Failed to parse amount")
			continue
		}

		lines = append(lines, Line{
			Amount:        amount,
			AccountNumber: item.LedgerAccount.Number,
			Label:         entry.Label,
		})
	}
	return lines, nil
}

func computeAmount(debitStr, creditStr string) (float64, error) {
	debit, err := strconv.ParseFloat(debitStr, 64)
	if err != nil {
		return 0, fmt.Errorf("parsing debit %q: %w", debitStr, err)
	}
	credit, err := strconv.ParseFloat(creditStr, 64)
	if err != nil {
		return 0, fmt.Errorf("parsing credit %q: %w", creditStr, err)
	}

	if debit != 0 {
		return debit, nil
	}
	return -credit, nil
}
