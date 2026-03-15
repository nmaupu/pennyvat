package api

import (
	"context"
	"time"

	"github.com/nmaupu/pennyvat/model"
	"github.com/samber/lo"
)

const (
	LedgerEntryLinesEndpoint = "/ledger_entry_lines"
)

type ledgerEntryLinesClient struct {
	*client
}

func (c *client) NewLedgerEntryLinesClient() *ledgerEntryLinesClient {
	return &ledgerEntryLinesClient{
		client: c,
	}
}

func (l *ledgerEntryLinesClient) ListLedgerEntryLines(ctx context.Context, year, month int, includeAccounts []model.LedgerAccount) ([]model.LedgerEntryLine, error) {
	firstDayOfMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	lastDayOfMonth := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC)
	accounts := []string{}
	for _, acc := range includeAccounts {
		accounts = append(accounts, acc.Number)
	}

	filter := []model.FilterEntry{
		{Field: "date", Operator: "gteq", Value: firstDayOfMonth.Format("2006-01-02")},
		{Field: "date", Operator: "lteq", Value: lastDayOfMonth.Format("2006-01-02")},
	}

	// The filter field is limited so we prefer filtering in code directly
	// if len(accountsIDs) > 0 {
	// 	filter = append(filter, FilterEntry{Field: "ledger_account_id", Operator: "in", Value: string(accountsIDsJSON)})
	// }

	l.client.Logger.Debug().
		Int("num_accounts", len(accounts)).
		Strs("account_number", accounts).
		Msg("accounts filtered")

	listFunc := func(f []model.FilterEntry, cursor string) (*model.LedgerEntryLinesResponse, error) {
		response := &model.LedgerEntryLinesResponse{}
		err := l.client.listPage(ctx, LedgerEntryLinesEndpoint, filter, cursor, response)
		return response, err
	}

	entryLines := []model.LedgerEntryLine{}
	it := NewIterator(l.client, filter, listFunc)
	for it.Next() {
		l.client.Logger.Trace().
			Str("func", "ListLedgerEntryLines").
			Msg("it.Next() is called")
		if it.Err() != nil {
			return nil, it.Err()
		}
		entryLines = append(entryLines, it.Items()...)
	}

	// Filter out accounts not included
	return lo.Filter(entryLines, func(item model.LedgerEntryLine, index int) bool {
		return lo.Contains(accounts, item.LedgerAccount.Number)
	}), nil
}
