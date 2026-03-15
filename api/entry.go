package api

import (
	"context"

	"github.com/nmaupu/pennyvat/model"
)

type LedgerEntryClient interface {
	Get(ctx context.Context, id int64) (*model.LedgerEntry, error)
}

type ledgerEntryClient struct {
	*client
}

func (l *ledgerEntryClient) Get(ctx context.Context, id int64) (*model.LedgerEntry, error) {
	entry := &model.LedgerEntry{}
	if err := l.get(ctx, "/ledger_entries", id, entry); err != nil {
		return nil, err
	}

	return entry, nil
}
