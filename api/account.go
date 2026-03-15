package api

import (
	"context"

	"github.com/nmaupu/pennyvat/model"
)

const (
	ledgerAccountsEndpoint = "/ledger_accounts"
)

type LedgerAccountsClient interface {
	ListLedgerAccountsByPrefix(ctx context.Context, prefix string) ([]model.LedgerAccount, error)
}

type ledgerAccountsClient struct {
	*client
}

func (l *ledgerAccountsClient) ListLedgerAccountsByPrefix(ctx context.Context, prefix string) ([]model.LedgerAccount, error) {
	filter := []model.FilterEntry{
		{
			Field:    "number",
			Operator: "start_with",
			Value:    prefix,
		},
	}

	listFunc := func(filter []model.FilterEntry, cursor string) (*model.LedgerAccountsResponse, error) {
		response := &model.LedgerAccountsResponse{}
		err := l.listPage(ctx, ledgerAccountsEndpoint, filter, cursor, response)
		return response, err
	}

	accounts := []model.LedgerAccount{}
	it := NewIterator(l.client, filter, listFunc)
	for it.Next() {
		l.logger.Trace().
			Str("prefix", prefix).
			Str("func", "ListLedgerAccountsByPrefix").
			Msg("it.Next() is called")
		if it.Err() != nil {
			return nil, it.Err()
		}
		accounts = append(accounts, it.Items()...)
	}

	return accounts, nil
}
