package api

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/nmaupu/pennyvat/model"
)

const (
	ledgerEntryLinesEndpoint = "/ledger_entry_lines"
)

type LedgerEntryLinesClient interface {
	ListLedgerEntryLines(ctx context.Context, year, month int, includeAccounts []model.LedgerAccount) ([]model.LedgerEntryLine, error)
	GetLetteredByID(ctx context.Context, id int64) ([]model.LedgerEntryLine, error)
	GetLetteredByURL(ctx context.Context, url string) ([]model.LedgerEntryLine, error)
	Get(ctx context.Context, id int64) (*model.LedgerEntryLine, error)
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

	filtered := []model.LedgerEntryLine{}
	for _, item := range entryLines {
		if _, ok := accountSet[item.LedgerAccount.Number]; ok {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}

func (l *ledgerEntryLinesClient) GetLetteredByID(ctx context.Context, id int64) ([]model.LedgerEntryLine, error) {
	l.logger.Debug().Int64("id", id).Msg("Calling entry lines lettered api")

	// BUG api: if using the migration header, it does not work with this call
	// Passing false for the migration header 'X-USE-2026-API-Changes'
	response := &model.LedgerEntryLinesResponse{}
	if err := l.get(ctx, fmt.Sprintf("%s/%d/lettered_ledger_entry_lines", ledgerEntryLinesEndpoint, id), response, false); err != nil {
		return nil, err
	}

	return response.Items, nil
}

func (l *ledgerEntryLinesClient) GetLetteredByURL(ctx context.Context, url string) ([]model.LedgerEntryLine, error) {
	// Getting ID from URL
	u, _ := strings.CutPrefix(url, l.baseURL)
	toks := strings.Split(u, "/")
	if len(toks) != 4 { // u begins with a slash
		return nil, fmt.Errorf("unable to extract ID from url %s", url)
	}

	id, err := strconv.ParseInt(toks[2], 10, 64)
	if err != nil {
		return nil, err
	}

	return l.GetLetteredByID(ctx, id)
}

func (l *ledgerEntryLinesClient) Get(ctx context.Context, id int64) (*model.LedgerEntryLine, error) {
	entry := &model.LedgerEntryLine{}
	if err := l.get(ctx, fmt.Sprintf("%s/%d", ledgerEntryLinesEndpoint, id), entry, true); err != nil {
		return nil, err
	}

	return entry, nil
}
