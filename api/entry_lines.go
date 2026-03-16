package api

import (
	"context"
	"time"

	"github.com/nmaupu/pennyvat/model"
)

const (
	ledgerEntryLinesEndpoint = "/ledger_entry_lines"
)

type LedgerEntryLinesClient interface {
	ListLedgerEntryLines(ctx context.Context, year, month int, includeAccounts []model.LedgerAccount) ([]model.LedgerEntryLine, error)
}

type ledgerEntryLinesClient struct {
	*client
}

func (l *ledgerEntryLinesClient) ListLedgerEntryLines(ctx context.Context, year, month int, includeAccounts []model.LedgerAccount) ([]model.LedgerEntryLine, error) {
	firstDayOfMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	lastDayOfMonth := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC)
	accountSet := make(map[string]struct{}, len(includeAccounts))
	accountNumbers := make([]string, 0, len(includeAccounts))
	for _, acc := range includeAccounts {
		accountSet[acc.Number] = struct{}{}
		accountNumbers = append(accountNumbers, acc.Number)
	}

	filter := []model.FilterEntry{
		{Field: "date", Operator: "gteq", Value: firstDayOfMonth.Format("2006-01-02")},
		{Field: "date", Operator: "lteq", Value: lastDayOfMonth.Format("2006-01-02")},
	}

	// The filter field is limited so we prefer filtering in code directly
	// if len(accountsIDs) > 0 {
	// 	filter = append(filter, FilterEntry{Field: "ledger_account_id", Operator: "in", Value: string(accountsIDsJSON)})
	// }

	l.logger.Debug().
		Int("num_accounts", len(accountNumbers)).
		Strs("account_number", accountNumbers).
		Msg("accounts filtered")

	listFunc := func(f []model.FilterEntry, cursor string) (*model.LedgerEntryLinesResponse, error) {
		response := &model.LedgerEntryLinesResponse{}
		err := l.listPage(ctx, ledgerEntryLinesEndpoint, filter, cursor, response)
		return response, err
	}

	it := NewIterator(filter, listFunc)
	entryLines, err := it.CollectAll()
	if err != nil {
		return nil, err
	}

	// Here we have all entries for a specifc month

	filtered := make([]model.LedgerEntryLine, 0, len(entryLines))
	for _, item := range entryLines {
		if _, ok := accountSet[item.LedgerAccount.Number]; ok {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}
